// Package diffract 实现夫琅禾费远场衍射的数值内核。
//
// # 物理模型
//
// 夫琅禾费（远场）衍射中，观察屏离衍射物足够远，屏上任意点的场强由
// 衍射物的傅里叶变换给出。本包只处理两类标准几何：
//
//   - 单缝（宽 a）：I(θ) = sinc²(β)，β = π a sinθ / λ，
//     sinc(x)=sin(x)/x，第一零点 sinθ1 = λ/a。
//   - 圆孔（径 D）：I(θ) = jinc²(x)，x = π D sinθ / λ，
//     jinc(x)=2J1(x)/x（J1 为第一类一阶贝塞尔函数），
//     第一暗环 sinθ1 = (3.831706/π)·λ/D ≈ 1.22 λ/D。
//
// 两个公式都以 sinθ 为自变量，不引入 sinθ≈θ 的小角近似；用户需要
// 小角声明时请使用 SmallAngleError / SmallAngleNote。
//
// # 单位约定
//
// 本包全部以国际单位制工作：波长、尺寸、屏距为米，角度为弧度。
// 上层（model / report / CLI）负责把算例 JSON 解析成这些单位。
//
// # 数值方法
//
// sinc 直接用 math.Sin；jinc 需要 J1(x)。J1 在 |x|≤25 用幂级数
// （绝对误差 <2e-7），|x|>25 用 Hankel 渐近展开（误差 <1e-15），
// 两者在 x=25 处衔接。jinc 在 |x|<1e-6 用泰勒级数避免相消误差。
//
// 解析零点之外，本包还提供数值核对工具：FindFirstZero 定位振幅因子
// 的第一个过零点，FindAngleAtIntensity 反查强度降到指定水平的角，
// SlitZeroNumeric / AiryZeroNumeric 把两者组合成可直接对照的求根器。
//
// # 远场判据
//
// 夫琅禾费公式只在屏距远大于瑞利距离 size²/λ 时成立。FarFieldDistance、
// FarFieldRatio、FarFieldNote 与 FraunhoferOK 用于核对算例是否满足
// 远场条件；报告层会输出这一判据，避免对近场数据硬套远场公式。
//
// # 分辨率
//
// 瑞利判据给出圆孔的最小可分辨角 θ = 1.22 λ/D。单缝不存在与圆孔
// 同源的 1.22 判据；把单缝零点公式套用到圆孔是常见错误，本包对两种
// 图样分别实现，并在 report.Check 中显式核对二者互不混淆。
package diffract
