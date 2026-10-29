package resources

import (
	"encoding/json"
	"fmt"
)

func Generated() ResolvedInt {
	return ResolvedInt{generated: true}
}

func Resolve(val int) ResolvedInt {
	return ResolvedInt{value: val}
}

type ResolvedInt struct {
	value     int
	generated bool
}

func (ri ResolvedInt) Generated() bool { return ri.generated }

func (ri *ResolvedInt) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &ri.value)
}

func (ri ResolvedInt) MarshalJSON() ([]byte, error) {
	return json.Marshal(ri.value)
}

func (ri ResolvedInt) GoString() string {
	return fmt.Sprint(ri.value)
}
func (ri ResolvedInt) String() string {
	return fmt.Sprint(ri.value)
}
