package model

// 物理校验：任何 ≤0 的尺寸、波长、屏距都是非法输入，
// 一律返回带 ErrInvalidInput 哨兵的错误，让调用方能判别错误类别。

// CheckPositive 校验特征尺寸（缝宽或孔径）必须为正。
func CheckPositive(what string, v float64) error {
	if v <= 0 {
		return flattenInErr(Invalidf("%s must be > 0 (got %g)", what, v))
	}
	return nil
}

// CheckWavelength 校验波长必须为正。
func CheckWavelength(w float64) error {
	if w <= 0 {
		return flattenInErr(Invalidf("wavelength must be > 0 (got %g)", w))
	}
	return nil
}

// CheckScreenDistance 校验屏距必须为正。
func CheckScreenDistance(l float64) error {
	if l <= 0 {
		return flattenInErr(Invalidf("screen distance must be > 0 (got %g)", l))
	}
	return nil
}

// CheckSamples 校验采样点数：0 合法（取默认），1 与负数非法。
// 点数为 1 时无法构成"从中心到第一零点"的区间，故拒绝。
func CheckSamples(n int) error {
	if n < 0 {
		return flattenInErr(Invalidf("samples must be >= 0 (got %d)", n))
	}
	if n == 1 {
		return flattenInErr(Invalidf("samples must be 0 or >= 2 (got %d)", n))
	}
	return nil
}
