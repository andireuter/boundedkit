export class Throughput {
  estimate(items: number, minutes: number): number {
    if (items < 0 || minutes <= 0) return 0
    return items / minutes
  }
}
