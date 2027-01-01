struct Throughput {
  func estimate(items: Int, minutes: Double) -> Double {
    guard items >= 0, minutes > 0 else { return 0 }
    return Double(items) / minutes
  }
}
