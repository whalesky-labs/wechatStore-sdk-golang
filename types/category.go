package types

import (
	"encoding/json"
	"strconv"
)

// CategoryPath lists the Compass category IDs from parent to child.
// Some live and video insight examples use a single quoted ID. Accept that
// form on input and send the documented hierarchy array on requests.
type CategoryPath []int64

func (path *CategoryPath) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		*path = CategoryPath{id}
		return nil
	}
	var ids []int64
	if err := json.Unmarshal(data, &ids); err != nil {
		return err
	}
	*path = ids
	return nil
}
