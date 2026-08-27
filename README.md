# fraun-diff

fraun-diff 是夫琅禾费单缝 / 圆孔衍射核算服务。用户以 JSON 给出缝宽或孔径、波长、屏距，工具核算单缝强度 I(θ)=sinc²(β)（β=π a sinθ/λ）或圆孔 Airy 图样 I(θ)=jinc²(x)（x=π D sinθ/λ），输出第一零点 / 第一暗环、主瓣半宽、半高全宽、圆孔瑞利分辨角 1.22λ/D。可用 HTTP（`-http :8080`，`/api/pattern`）或 CLI。小角近似 sinθ≈θ 只在 θ≤5° 附近误差小于 1%，核算始终用 sinθ 精确值。

## 用法

```text
go run . pattern example/slit-633.json
```

`pattern` 打印 HeNe 单缝（a=0.1 mm，λ=633 nm，L=1 m）的图样核算：第一零点约 0.36°、屏上位置约 6.3 mm、半高全宽、9 个采样点的强度与参考衰减角。圆孔算例：

```text
go run . pattern example/circular-633.json
```

其它子命令：

```text
fraun-diff check <算例.json>      交叉规则自查（缩放关系 / 非法输入 / 图样区分 / 解析 vs 数值）
fraun-diff version
fraun-diff help
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/slit-633.json | go run . pattern -
```

## 算例格式

`example/slit-633.json` 是预置的单缝算例：

```json
{
  "name": "HeNe single slit",
  "kind": "slit",
  "a": 0.0001,
  "wavelength": 633e-9,
  "screen_distance": 1.0,
  "samples": 9
}
```

- 顶层 `kind` 必填，`"slit"` 用 `a`（缝宽），`"aperture"` 用 `diameter`（孔径）。
- `wavelength`、`screen_distance` 必填，单位米，必须为正。
- `samples` 可选，默认 9；0 或省略取默认，1 与负数非法。
- `name`、`notes` 可选，仅用于展示。

## 关键约定

- 单缝强度用 sinc²，圆孔强度用 jinc²（jinc(x)=2J1(x)/x，J1 为第一类一阶贝塞尔函数），两套公式互不混用；圆孔第一暗环 sinθ1=(3.831706/π)λ/D≈1.22λ/D，瑞利分辨角 1.22λ/D。
- 所有角度以 sinθ 精确计算，输出同时给弧度和角度；屏上位置 y=L·tanθ。
- 交叉规则（`check` 子命令可自查）：只把 a 加倍 ⇒ 零点角约减半；只把 λ 加倍 ⇒ 图样角度放大一倍；只把 L 加倍 ⇒ 线尺寸加倍、角宽度不变；圆孔暗环不是单缝零点公式。
- N 缝光栅主极大仍在 mλ/d；光谱扫描中断只保留已完成波长点，续扫必须接回完整扫描。
- 远场判据：屏距 L 应远大于瑞利距离 size²/λ，报告会输出 L/(size²/λ) 的核对结果。

## 失败行为

kind 缺失或非法、a≤0 / D≤0、波长≤0、屏距≤0、samples<0 或 =1、JSON 非法或含尾随内容、文件不存在——一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . pattern example/slit-633.json
go run . -http :8080
```

## 目录

- `internal/model/` — 算例 JSON 模型、物理校验、统一访问接口
- `internal/diffract/` — 衍射内核：sinc/jinc/J1、单缝与圆孔图样、分辨率、数值求根、远场判据
- `internal/report/` — 报表构建与渲染、交叉规则自查
- `example/` — 离线小算例
