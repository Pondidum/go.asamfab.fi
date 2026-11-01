package resources

import (
	"encoding/json"
	"fmt"
)

func Generated[T any]() Resolved[T] {
	return Resolved[T]{generated: true}
}

func Resolve[T any](val T) Resolved[T] {
	return Resolved[T]{value: val}
}

type Resolved[T any] struct {
	value     T
	generated bool
}

func (ri Resolved[T]) Generated() bool { return ri.generated }
func (ri Resolved[T]) Value() T        { return ri.value }
func (ri *Resolved[T]) Set(value T) {
	ri.value = value
	ri.generated = false // maybe?
}

func (ri *Resolved[T]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &ri.value)
}

func (ri Resolved[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(ri.value)
}

func (ri Resolved[T]) GoString() string {
	return fmt.Sprint(ri.value)
}
func (ri Resolved[T]) String() string {
	return fmt.Sprint(ri.value)
}
