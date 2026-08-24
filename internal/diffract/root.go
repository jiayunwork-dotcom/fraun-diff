package diffract

import (
	"fmt"
	"math"
)

// Root 表示在一维函数上定位到的根。
type Root struct {
	// X 是根的近似位置。
	X float64
	// OK 表示是否在扫描范围内找到了根。
	OK bool
	// Tries 是实际消耗的扫描区间数。
	Tries int
}

// FindFirstZero 沿 [from, from+maxTries*step] 扫描 f，用二分法定位
// 第一个穿过零的点。f 必须在零点两侧异号（例如单缝振幅因子 sinc
// 或圆孔振幅因子 jinc），纯粹的非负强度函数不适用。全程无过零时
// OK=false。step 非正或 maxTries 过小返回 error。
func FindFirstZero(f func(float64) float64, from, step float64, maxTries int) (Root, error) {
	if step <= 0 {
		return Root{}, fmt.Errorf("step must be > 0 (got %g)", step)
	}
	if maxTries < 2 {
		return Root{}, fmt.Errorf("maxTries must be >= 2 (got %d)", maxTries)
	}
	prevX := from
	prevF := f(prevX)
	for i := 1; i <= maxTries; i++ {
		x := from + float64(i)*step
		fx := f(x)
		if prevF == 0 {
			return Root{X: prevX, OK: true, Tries: i}, nil
		}
		if (prevF > 0 && fx <= 0) || (prevF < 0 && fx >= 0) {
			return Root{X: bisect(f, prevX, x, prevF, fx), OK: true, Tries: i}, nil
		}
		prevX, prevF = x, fx
	}
	return Root{X: prevX, OK: false, Tries: maxTries}, nil
}

// bisect 在 [lo, hi]（端点值异号）上二分求 f 的根，收敛到 1e-12。
func bisect(f func(float64) float64, lo, hi, flo, _ float64) float64 {
	for k := 0; k < 80; k++ {
		mid := (lo + hi) / 2
		fm := f(mid)
		if fm == 0 {
			return mid
		}
		if (flo > 0) != (fm > 0) {
			hi = mid
		} else {
			lo, flo = mid, fm
		}
		if hi-lo < 1e-12 {
			break
		}
	}
	return (lo + hi) / 2
}

// SlitZeroNumeric 用数值法求单缝振幅因子 sinc(β) 的第一个零点角。
// 它与解析第一零点 sinθ1=λ/a 对照，用于 check 子命令的解析 vs 数值规则。
func SlitZeroNumeric(p *SlitPattern) (Root, error) {
	return FindFirstZero(func(theta float64) float64 {
		return Sinc(p.Beta(theta))
	}, 0, 0.001, 2000)
}

// AiryZeroNumeric 用数值法求圆孔振幅因子 jinc(x) 的第一个零点角。
// 它与解析第一暗环 sinθ1≈1.22λ/D 对照。
func AiryZeroNumeric(p *AiryPattern) (Root, error) {
	return FindFirstZero(func(theta float64) float64 {
		return Jinc(p.X(theta))
	}, 0, 0.001, 2000)
}

// FindAngleAtIntensity 从 from 起以固定步长扫描强度，返回强度首次
// 降到 level（含）以下的角度。主瓣从中心单调下降到第一零点的区段
// 内适用，用于数值反查 50%/10%/1% 参考角。扫描范围内强度始终高于
// level 时返回 OK=false。步长非正或扫描次数过小返回 error。
func FindAngleAtIntensity(p PatternSampler, from, step, level float64, maxTries int) (float64, bool, error) {
	if step <= 0 {
		return 0, false, fmt.Errorf("step must be > 0 (got %g)", step)
	}
	if maxTries < 2 {
		return 0, false, fmt.Errorf("maxTries must be >= 2 (got %d)", maxTries)
	}
	prevX := from
	prevI := p.Intensity(prevX)
	for i := 1; i <= maxTries; i++ {
		x := from + float64(i)*step
		ix := p.Intensity(x)
		if ix <= level {
			den := prevI - ix
			if den <= 0 {
				return x, true, nil
			}
			t := (prevI - level) / den
			return prevX + t*(x-prevX), true, nil
		}
		prevX, prevI = x, ix
	}
	return prevX, false, nil
}

// RelDiff 返回 |a−b|/max(|a|,|b|,1e-300)，用于比例对照的文案。
func RelDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	m := math.Max(math.Abs(a), math.Abs(b))
	if m < 1e-300 {
		m = 1e-300
	}
	return d / m
}
