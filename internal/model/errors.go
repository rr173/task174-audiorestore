package model

import (
	"errors"
	"fmt"
)

// 领域错误：HTTP 层据此映射为 4xx/5xx 响应。
var (
	ErrNotFound          = errors.New("资源不存在")
	ErrConflict          = errors.New("版本冲突")
	ErrInvalidArgument   = errors.New("参数非法")
	ErrOutOfBoundary     = errors.New("越出资产边界")
	ErrProtectedRegion   = errors.New("落入保护区")
	ErrAnchorOutOfRange  = errors.New("响度锚点超限")
	ErrStaleReference    = errors.New("候选引用失效摘要")
	ErrDeliveredFrozen   = errors.New("已交付方案不可直接编辑")
	ErrOverlap           = errors.New("候选区间重叠")
	ErrBadTransition     = errors.New("非法状态流转")
	ErrDuplicate         = errors.New("重复提交")
)

// NotFoundError 包装资源缺失错误并携带资源标识。
type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s %q 不存在", e.Resource, e.ID)
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// ConflictError 表示并发修改导致的版本冲突。
type ConflictError struct {
	Detail string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("并发冲突：%s", e.Detail)
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

// ValidationError 表示单个字段校验失败。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("字段 %s 校验失败：%s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error { return ErrInvalidArgument }

// IsNotFound 判断错误是否为资源缺失。
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsConflict 判断错误是否为并发冲突。
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsInvalid 判断错误是否为参数非法。
func IsInvalid(err error) bool { return errors.Is(err, ErrInvalidArgument) }
