// Package model 定义夫琅禾费衍射算例的 JSON 模型、物理校验与
// 衍射对象的统一访问接口。
//
// # 算例格式
//
// 顶层必须有 kind 字段，取值 "slit"（单缝）或 "aperture"（圆孔）。
// 所有长度字段单位为米。通用字段：
//
//	wavelength      波长 λ，必填，>0
//	screen_distance 屏距 L，必填，>0
//	samples         采样点数，可选，0 表示默认 9；1 与负数非法
//	name            算例名，可选
//	notes           说明文字，可选
//
// 单缝额外字段 a（缝宽，必填，>0）；圆孔额外字段 diameter（孔径，
// 必填，>0）。
//
// # 失败可见
//
// 任何非法输入（kind 缺失/未知、尺寸或波长或屏距 ≤0、samples 非法、
// JSON 语法错误、文件不存在）都会返回带 ErrInvalidInput 哨兵的错误，
// 错误文案面向终端用户，可被 CLI 直接写入 stderr。
//
// # 接口
//
// Case 是单缝与圆孔共享的最小访问面（Kind / Size / Validate）。
// 读取波长、屏距、采样数等请用 WavelengthOf、ScreenDistanceOf、
// SamplesOf、NameOf、NotesOf；它们对两种几何统一取值。
package model
