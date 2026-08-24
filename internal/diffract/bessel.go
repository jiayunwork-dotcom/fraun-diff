package diffract

import "math"

// besselSeries 在 |x| ≤ 25 上用幂级数计算 J1(x)：
//
//	J1(x) = (x/2) Σ_{k=0}^∞ (-1)^k (x/2)^(2k) / (k! (k+1)!)
//
// 项用递推 term_{k+1} = term_k · (x/2)² / ((k+1)(k+2)) 计算，避免阶乘
// 溢出。|x| ≤ 25 时前 100 项收敛，浮点消去造成的绝对误差低于 2e-7。
func besselSeries(x float64) float64 {
	half := x / 2
	xx := half * half
	term := 1.0
	sum := 0.0
	for k := 0; k < 100; k++ {
		if k%2 == 0 {
			sum += term
		} else {
			sum -= term
		}
		term *= xx / float64((k+1)*(k+2))
		if math.Abs(term) < 1e-18*math.Abs(sum) {
			break
		}
	}
	return half * sum
}

// besselAsymptotic 在 |x| > 25 上用 Hankel 渐近展开计算 J1(x)：
//
//	J1(x) ≈ sqrt(2/(πx)) [ P(x) cos(x−3π/4) − Q(x) sin(x−3π/4) ]
//	P(x) = 1 − 15/(128 x²) + 105/(1024 x⁴) − 945/(32768 x⁶)
//	       + 10395/(1048576 x⁸) − 135135/(134217728 x¹⁰)
//	Q(x) = 3/(8x) − 105/(512 x³) + 2835/(32768 x⁵)
//	       − 62370/(2097152 x⁷) + 945945/(134217728 x⁹)
//
// x ≥ 25 时被忽略项低于 1e-15，与幂级数的衔接差低于 2e-7。
func besselAsymptotic(x float64) float64 {
	x2 := x * x
	p := 1 - 15.0/(128*x2)
	p += 105.0 / (1024 * x2 * x2)
	p -= 945.0 / (32768 * x2 * x2 * x2)
	p += 10395.0 / (1048576 * x2 * x2 * x2 * x2)
	p -= 135135.0 / (134217728 * x2 * x2 * x2 * x2 * x2)

	q := 3.0 / (8 * x)
	q -= 105.0 / (512 * x * x2)
	q += 2835.0 / (32768 * x * x2 * x2)
	q -= 62370.0 / (2097152 * x * x2 * x2 * x2)
	q += 945945.0 / (134217728 * x * x2 * x2 * x2 * x2)

	theta := x - 3*math.Pi/4
	return math.Sqrt(2/(math.Pi*x)) * (p*math.Cos(theta) - q*math.Sin(theta))
}

// BesselJ1 计算第一类一阶贝塞尔函数 J1(x)。
//
// 小自变量走幂级数（|x| ≤ 25，绝对误差低于 2e-7），大自变量走渐近
// 展开（|x| > 25）。J1 是奇函数，负自变量的结果取正自变量结果的
// 相反数，避免渐近分支在负 x 下对 √(2/(πx)) 开负根。
func BesselJ1(x float64) float64 {
	ax := math.Abs(x)
	if ax < 1e-10 {
		return x / 2
	}
	if ax <= 25 {
		return besselSeries(x)
	}
	v := besselAsymptotic(ax)
	if x < 0 {
		return -v
	}
	return v
}
