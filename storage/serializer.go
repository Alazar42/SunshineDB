package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type Serializer struct{}

func NewSerializer() *Serializer {
	return &Serializer{}
}

func (s *Serializer) SerializeRow(row *Row, schema *Schema) ([]byte, error) {
	buf := bytes.NewBuffer([]byte{})

	for i, val := range row.Values {
		colType := schema.GetColumnType(i)
		switch colType {
		case INT_TYPE:
			if intVal, ok := val.(int64); ok {
				binary.Write(buf, binary.LittleEndian, intVal)
			} else {
				return nil, fmt.Errorf("expected int64 for column %d", i)
			}
		case TEXT_TYPE:
			if strVal, ok := val.(string); ok {
				strBytes := []byte(strVal)
				binary.Write(buf, binary.LittleEndian, int32(len(strBytes)))
				buf.Write(strBytes)
			} else {
				return nil, fmt.Errorf("expected string for column %d", i)
			}
		}
	}

	return buf.Bytes(), nil
}

func (s *Serializer) DeserializeRow(data []byte, schema *Schema) (*Row, error) {
	buf := bytes.NewReader(data)
	row := &Row{Values: make([]interface{}, len(schema.Columns))}

	for i, col := range schema.Columns {
		switch col.Type {
		case INT_TYPE:
			var val int64
			if err := binary.Read(buf, binary.LittleEndian, &val); err != nil {
				return nil, err
			}
			row.Values[i] = val
		case TEXT_TYPE:
			var strLen int32
			if err := binary.Read(buf, binary.LittleEndian, &strLen); err != nil {
				return nil, err
			}
			strBytes := make([]byte, strLen)
			if _, err := buf.Read(strBytes); err != nil {
				return nil, err
			}
			row.Values[i] = string(strBytes)
		}
	}

	return row, nil
}
