// Command fraun-diff 是夫琅禾费单缝 / 圆孔衍射核算命令行工具。
//
// 用户以 JSON 给出缝宽或孔径、波长、屏距，工具核算单缝
// I(θ)=sinc²(β)（β=π a sinθ/λ）或圆孔 Airy 图样 I(θ)=jinc²(x)
// （x=π D sinθ/λ），打印第一零点 / 第一暗环、主瓣半宽、半高全宽、
// 屏上位置与若干 θ 的归一化强度，圆孔另给瑞利分辨角 1.22λ/D。
//
// 子命令：
//
//	fraun-diff pattern <算例.json>   核算并打印衍射图样
//	fraun-diff check <算例.json>     交叉规则自查（缩放 / 报错 / 图样区分）
//	fraun-diff version               打印版本
//	fraun-diff help                  显示帮助
//
// 算例文件路径写 "-" 表示从 stdin 读取。
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
package main

import (
	"fmt"
	"os"

	"fraun-diff/internal/model"
	"fraun-diff/internal/report"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `fraun-diff —— 夫琅禾费单缝 / 圆孔衍射核算

用法:
  fraun-diff pattern <算例.json>    核算图样：第一零点/暗环、半宽、FWHM、采样强度
  fraun-diff check <算例.json>      交叉规则自查（缩放关系 / 非法输入 / 图样区分）
  fraun-diff version                打印版本
  fraun-diff help                   显示本帮助

算例示例:
  fraun-diff pattern example/slit-633.json
  fraun-diff pattern example/circular-633.json

算例文件可写 "-" 从 stdin 读取：
  cat example/slit-633.json | fraun-diff pattern -

输入 JSON 字段（长度单位均为米）:
  顶层: kind（"slit" 或 "aperture"，必填）、name（可选）、
        wavelength（必填）、screen_distance（必填）、
        samples（可选，默认 9）、notes（可选）
  单缝: a（缝宽，必填）；圆孔: diameter（孔径，必填）

强度公式:
  单缝 I(θ)=sinc²(β)，β=π a sinθ/λ，第一零点 sinθ1=λ/a
  圆孔 I(θ)=jinc²(x)，x=π D sinθ/λ，第一暗环 sinθ1≈1.22 λ/D，
      瑞利分辨角 θ=1.22 λ/D
  小角近似 sinθ≈θ 仅在 θ≤5° 附近误差小于 1%，其余请用 sinθ 精确值

输出内容:
  pattern 打印第一零点/暗环的角度与屏上位置（y1=L·tanθ1）、主瓣半宽、
  半高全宽 FWHM、圆孔的瑞利分辨角，以及 θ 从 0 到 2θ1 的归一化强度
  采样表和主瓣衰减到 50%/10%/1% 的参考角度。
  check 打印交叉规则自查：缩放关系、非法输入必须报错、圆孔图样与
  单缝 sinc 的区分、解析零点与数值求根对照。

把屏上刻度换算成角度（反向定位）:
  出射角 θ = atan(y / L)，其中 y 是屏上离开光轴的距离。pattern 输出
  的屏上位置列就是 L·tanθ，两者一致。

失败行为:
  kind 缺失或非法、a≤0 / D≤0、λ≤0、屏距≤0、samples<0 或 =1、
  JSON 非法或含尾随内容、文件不存在——一律向 stderr 输出错误信息
  并以非零退出码结束，绝不静默给出数值。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 fraun-diff help 查看用法")
	}
	switch args[0] {
	case "pattern":
		if len(args) < 2 {
			fail("pattern 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runPattern(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("fraun-diff %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 fraun-diff help 查看用法", args[0])
	}
}

// runPattern 加载算例、核算并打印图样报告。
func runPattern(path string) {
	c, err := loadCase(path)
	if err != nil {
		fail("%v", err)
	}
	r, err := report.BuildPattern(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(r.String())
	fmt.Printf("概要：%s\n", r.Summary())
}

// runCheck 加载算例并执行交叉规则自查。
func runCheck(path string) {
	c, err := loadCase(path)
	if err != nil {
		fail("%v", err)
	}
	checks, err := report.RunChecks(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== %s ==\n", report.CheckRulesText(c.Kind()))
	fmt.Print(report.RenderChecks(checks))
}

// loadCase 按路径加载算例；路径为 "-" 时从 stdin 读取。
func loadCase(path string) (model.Case, error) {
	if path == "-" {
		return model.ReadFrom(os.Stdin)
	}
	return model.LoadFile(path)
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "fraun-diff: "+format+"\n", a...)
	os.Exit(1)
}
