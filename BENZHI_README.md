# fraun-diff：夫琅禾费单缝 / 圆孔衍射核算命令行工具

fraun-diff 读入缝宽或孔径、波长、屏距（JSON），核算单缝强度 I(θ)=sinc²(β)（β=π a sinθ/λ）或圆孔 Airy 图样 I(θ)=jinc²(x)（x=π D sinθ/λ），输出第一零点 / 第一暗环的角度与屏上位置、主瓣半宽、半高全宽、瑞利分辨角 1.22λ/D 与归一化强度采样。

## 构建 / 运行 / 测试

```text
go build ./...
go run . pattern example/slit-633.json
go test ./...
```

其他子命令见项目 `README.md`：`check`（交叉规则自查）、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
