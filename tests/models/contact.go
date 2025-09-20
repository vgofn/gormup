package models

import (
	"database/sql/driver"
	"encoding/json"
)

type TestContact struct {
	Name    string
	Phone   string
	Address string
	Point   []int
}

func (m *TestContact) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}

	result := TestContact{}
	err := json.Unmarshal(bytes, &result)
	if err != nil {
		return err
	}
	*m = result

	return err
}

func (m TestContact) Value() (driver.Value, error) {
	b, err := json.Marshal(m)
	return b, err
}

func (TestContact) GormDataType() string {
	return "jsonb"
}
