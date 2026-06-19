package storage

type Row struct {
	Values []interface{}
}

func NewRow(values []interface{}) *Row {
	return &Row{Values: values}
}

func (r *Row) GetValue(index int) interface{} {
	if index >= 0 && index < len(r.Values) {
		return r.Values[index]
	}
	return nil
}

func (r *Row) GetInt(index int) int64 {
	if val, ok := r.Values[index].(int64); ok {
		return val
	}
	return 0
}

func (r *Row) GetString(index int) string {
	if val, ok := r.Values[index].(string); ok {
		return val
	}
	return ""
}
