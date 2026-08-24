// Package model 定义夫琅禾费衍射算例的领域模型：算例 JSON 解码、
// 物理校验与衍射对象的统一访问接口。单缝与圆孔共享同一份接口，
// 内核与报表层只依赖该接口，不感知具体几何。
package model

import (
	"errors"
	"fmt"
)

// ErrInvalidInput 是所有非法输入的统一错误哨兵。CLI 层据此把错误
// 写入 stderr 并以非零退出码结束，绝不静默给出数值。
var ErrInvalidInput = errors.New("invalid input")

// Invalidf 构造带哨兵的输入错误。文案面向终端用户，可直接打印。
func Invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

// Kind 标识衍射对象的几何类型。
type Kind string

const (
	// KindSlit 是单缝（夫琅禾费单缝衍射）。
	KindSlit Kind = "slit"
	// KindAperture 是圆孔（夫琅禾费圆孔衍射，Airy 斑）。
	KindAperture Kind = "aperture"
)

// IsKnown 报告 Kind 是否为受支持的几何类型。
func (k Kind) IsKnown() bool {
	switch k {
	case KindSlit, KindAperture:
		return true
	default:
		return false
	}
}

// String 返回 Kind 的可读描述。
func (k Kind) String() string {
	switch k {
	case KindSlit:
		return "单缝"
	case KindAperture:
		return "圆孔"
	default:
		return "未知"
	}
}

// ParseKind 把 JSON 中的字符串解析为 Kind；未知值返回 error，
// 文案提示受支持的两个取值。
func ParseKind(s string) (Kind, error) {
	switch Kind(s) {
	case KindSlit:
		return KindSlit, nil
	case KindAperture:
		return KindAperture, nil
	default:
		return "", Invalidf("unknown kind %q: must be \"slit\" or \"aperture\"", s)
	}
}

// Case 是所有可核算衍射对象共有的访问面。
type Case interface {
	// Kind 返回对象类型。
	Kind() Kind
	// Size 返回特征尺寸：单缝为缝宽 a，圆孔为孔径 D，单位米。
	Size() float64
	// Validate 做物理校验；任何非正尺寸、波长或屏距都返回 error。
	Validate() error
}

// Description 返回对象的一句话描述，用于报表标题。
func Description(c Case) string {
	switch c.Kind() {
	case KindSlit:
		return "单缝夫琅禾费衍射"
	case KindAperture:
		return "圆孔夫琅禾费衍射（Airy 斑）"
	default:
		return "未知衍射对象"
	}
}

// DescribeOf 返回算例参数的一句话描述（含尺寸、波长、屏距），
// 供 CLI 在核算前回显输入。
func DescribeOf(c Case) string {
	switch c := c.(type) {
	case *Slit:
		return c.Describe()
	case *Aperture:
		return c.Describe()
	default:
		return Description(c)
	}
}

// IsInvalid 报告 err 是否属于输入非法类错误。
func IsInvalid(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}

// WavelengthOf 返回算例波长，单位米。
func WavelengthOf(c Case) float64 {
	switch c := c.(type) {
	case *Slit:
		return c.Wavelength
	case *Aperture:
		return c.Wavelength
	}
	return 0
}

// ScreenDistanceOf 返回算例屏距，单位米。
func ScreenDistanceOf(c Case) float64 {
	switch c := c.(type) {
	case *Slit:
		return c.ScreenDistance
	case *Aperture:
		return c.ScreenDistance
	}
	return 0
}

// SamplesOf 返回算例采样点数；0 表示使用报表层默认值。
func SamplesOf(c Case) int {
	switch c := c.(type) {
	case *Slit:
		return c.Samples
	case *Aperture:
		return c.Samples
	}
	return 0
}

// NameOf 返回算例名，可空。
func NameOf(c Case) string {
	switch c := c.(type) {
	case *Slit:
		return c.Name
	case *Aperture:
		return c.Name
	}
	return ""
}

// NotesOf 返回算例说明文字，可空。
func NotesOf(c Case) []string {
	switch c := c.(type) {
	case *Slit:
		return c.Notes
	case *Aperture:
		return c.Notes
	}
	return nil
}
