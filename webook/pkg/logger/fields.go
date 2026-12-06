// Author: Lutong.li
package logger

func String(key, val string) Field {
	return Field{
		key:   key,
		Value: val,
	}
}

func Int64(key string, val int64) Field {
	return Field{
		key:   key,
		Value: val,
	}
}

func Int32(key string, val int32) Field {
	return Field{
		key:   key,
		Value: val,
	}
}

func Error(err error) Field {
	return Field{
		key:   "error",
		Value: err.Error(),
	}
}
