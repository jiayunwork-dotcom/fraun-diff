package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
)

// rawCase 只用于第一段解码：先读出 kind 字段，再按类型解码剩余字段。
type rawCase struct {
	Kind Kind `json:"kind"`
}

// Parse 把算例 JSON 字节解码成 Case。kind 必须是 "slit" 或 "aperture"；
// 其余字段缺失、类型错误或物理非法都返回 error，绝不返回部分构造的对象。
// JSON 主体之后若还跟着第二个值或散文本，也视为非法输入。
func Parse(data []byte) (Case, error) {
	var raw rawCase
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&raw); err != nil {
		return nil, Invalidf("invalid JSON: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, Invalidf("invalid JSON: trailing data after the case object")
	}
	switch raw.Kind {
	case KindSlit:
		var s Slit
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, Invalidf("invalid slit JSON: %v", err)
		}
		if err := s.Validate(); err != nil {
			return nil, err
		}
		return &s, nil
	case KindAperture:
		var a Aperture
		if err := json.Unmarshal(data, &a); err != nil {
			return nil, Invalidf("invalid aperture JSON: %v", err)
		}
		if err := a.Validate(); err != nil {
			return nil, err
		}
		return &a, nil
	default:
		return nil, Invalidf("unknown kind %q: must be \"slit\" or \"aperture\"",
			string(raw.Kind))
	}
}

// ReadFrom 从 reader 读入全部字节并解析。stdin 用例中 reader 是
// os.Stdin；主体之外的尾随内容同样被 Parse 拒绝。
func ReadFrom(r io.Reader) (Case, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, Invalidf("read input: %v", err)
	}
	return Parse(data)
}

// LoadFile 读取路径对应的算例文件并解析。文件不存在返回 error。
func LoadFile(path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, Invalidf("file %q does not exist", path)
		}
		return nil, Invalidf("read file %q: %v", path, err)
	}
	return Parse(data)
}
