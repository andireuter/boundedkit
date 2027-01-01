import {
  AggregateRoot,
  Entity,
  EntityId,
  type Mapper,
  Result,
  type UseCase,
  UseCaseError,
  ValidationDecorator,
  type Validator,
  ValueObject,
} from "@andireuter/boundedkit"

const { EntityId: imported } = await import("@andireuter/boundedkit")
const batchId = new EntityId("batch-1")
const restored = new imported(batchId.value)
const value: string | number = restored.value

if (
  EntityId !== imported ||
  !(restored instanceof EntityId) ||
  typeof value !== "string" ||
  !batchId.equals(restored) ||
  new EntityId(7).equals(new EntityId("7"))
) {
  throw new Error("Broken package identity or identifier contract")
}

// @ts-expect-error Arbitrary objects are outside the public constructor contract.
const invalid: ConstructorParameters<typeof EntityId> = [{}]
void invalid

class Capacity extends ValueObject {
  constructor(readonly count: number) {
    super()
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.count === other.count
  }
}

class Batch extends AggregateRoot {
  constructor(
    readonly capacity: Capacity,
    id?: EntityId,
  ) {
    super(id)
  }
}

class Item extends Entity {}

const root = new Batch(new Capacity(24), batchId)
const updated = new Batch(new Capacity(14), root.id)
const item = new Item(root.id)
if (
  !root.equals(updated) ||
  root.equals(item) ||
  root.capacity.equals(updated.capacity) ||
  !root.capacity.equals(new Capacity(24))
) {
  throw new Error("Broken domain equality")
}

function size(result: Result<number>): number {
  if (result.isFailure) throw result.error
  return result.value
}

const failure = Result.fail(new RangeError("full"))
if (size(Result.ok(0)) !== 0 || !Result.ok().isSuccess || !failure.isFailure) {
  throw new Error("Broken result factories")
}

const notice = { name: "status", message: "Ready" }
const delivered: Result<typeof notice> = Result.ok(notice)
if (delivered.isFailure || delivered.value !== notice) {
  throw new Error("A data record must remain a success payload")
}

class Rejection extends Error {
  readonly code = "rejected"
}

function forwardFailure<E extends Error>(error: E) {
  return Result.fail(error)
}

const rejection = new Rejection()
const rejectedCode: string = forwardFailure(rejection).error.code
if (rejectedCode !== rejection.code) throw new Error("Lost typed failure")

// These expressions must fail declaration checks and never run.
function invalidUsage() {
  // @ts-expect-error An ordinary entity cannot satisfy a root-only contract.
  const invalidRoot: AggregateRoot = item
  // @ts-expect-error The identity of an existing root is immutable.
  root.id = new EntityId("other")
  // @ts-expect-error Void completion cannot replace a required number.
  size(Result.ok())
  // @ts-expect-error Successful outcomes cannot carry an error.
  size({ isSuccess: true, isFailure: false, value: 1, error: new Error() })
  // @ts-expect-error Errors go through the failure factory.
  Result.ok(new Error())
  // @ts-expect-error Error subclasses also go through the failure factory.
  Result.ok(rejection)
  // @ts-expect-error A record with name and message is data.
  Result.fail(notice)
  // @ts-expect-error A failure requires an error.
  Result.fail()
  return invalidRoot
}
void invalidUsage

const rule: Validator<number> = {
  validate: (input) =>
    input >= 0 ? Result.ok() : Result.fail(new UseCaseError("invalid")),
}
const checks = new ValidationDecorator<number>().add(rule)
const mapper: Mapper<Capacity, number, UseCaseError> = {
  toDomain(count) {
    const checked = checks.validate(count)
    if (checked.isFailure) return checked
    return Result.ok(new Capacity(count))
  },
  toRepresentation: (model) => model.count,
}
const load: UseCase<number, Capacity> = {
  async execute(input) {
    return mapper.toDomain(input)
  },
}
const loaded = await load.execute(8)
const rejected = await load.execute(-1)
if (
  loaded.isFailure ||
  mapper.toRepresentation(loaded.value) !== 8 ||
  rejected.isSuccess ||
  rejected.error.message !== "invalid"
) {
  throw new Error("Broken application or mapping contract")
}

function invalidContracts() {
  // @ts-expect-error A typed request cannot be omitted.
  void load.execute()
  // @ts-expect-error A projection requires a domain value.
  mapper.toRepresentation(8)
  // @ts-expect-error A validator must return an outcome.
  checks.add({ validate: () => true })

  const general = new ValidationDecorator<string | number>()
  // @ts-expect-error A string-only rule cannot be added through another reference.
  const strings: ValidationDecorator<string> = general
  const specific = new ValidationDecorator<number, Rejection>()
  // @ts-expect-error A rule returning an arbitrary Error cannot be added here.
  const broad: ValidationDecorator<number, Error> = specific
  const readOnly: Validator<number, Error> = specific
  return { strings, broad, readOnly }
}
void invalidContracts
