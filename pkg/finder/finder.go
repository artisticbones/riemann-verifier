package finder

// FindZeros 并发扫描区间 [tMin, tMax]（步长 step），利用变号检测与求根器
// 返回按升序排列的临界线零点虚部列表，要求并发安全且通过 -race 检测。
func FindZeros(tMin, tMax, step, tol float64, workers int) []float64 {
	panic("TODO: unimplemented")
}
