package main

import (
	"fmt"
	"net/http"
	"os"

	"fraun-diff/internal/model"
	"fraun-diff/internal/report"
	"fraun-diff/internal/server"
)

const version = "1.0.0"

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
	case "-http", "--http":
		runHTTP(args[1:])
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

func runHTTP(args []string) {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	if len(args) > 1 {
		fail("-http 至多一个监听地址")
	}
	fmt.Printf("fraun-diff HTTP on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, server.New("web", "example/slit-633.json")); err != nil {
		fail("HTTP: %v", err)
	}
}

func loadCase(path string) (model.Case, error) {
	if path == "-" {
		return model.ReadFrom(os.Stdin)
	}
	return model.LoadFile(path)
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "fraun-diff: "+format+"\n", a...)
	os.Exit(1)
}
