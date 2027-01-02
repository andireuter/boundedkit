package boundedkit

// Mapper translates between a domain model and its external representation
// without I/O. ToDomain validates and restores a model. ToRepresentation
// projects a valid model, preserving identity and all meaningful data.
type Mapper[Model, Representation any, Failure error] interface {
	ToDomain(Representation) Result[Model, Failure]
	ToRepresentation(Model) Representation
}
