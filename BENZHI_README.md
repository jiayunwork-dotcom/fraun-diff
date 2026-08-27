# fraun-diff：Go 夫琅禾费单缝/圆孔衍射 Web 服务（sinc² / Airy + 前端控制台）

输入缝宽或孔径、波长与屏距，算出单缝 I=sinc²(β) 或圆孔 Airy 图样，以及第一零点/暗环。圆孔暗环不是单缝零点公式；N 缝主极大仍在 mλ/d，扫描中断只保留已算完的波长点。小角近似 sinθ≈θ 只在 θ≤5° 附近可用，核算始终用 sinθ。

## 构建 / 运行 / 测试

```text
go build ./...
./fraun-diff -http :8080
curl -s http://127.0.0.1:8080/api/example
go run . pattern example/slit-633.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name fraun-diff-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port fraun-diff-b14 8080 | cut -d: -f2)/api/example
docker rm -f fraun-diff-b14
```
