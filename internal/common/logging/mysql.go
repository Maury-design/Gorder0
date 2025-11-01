package logging

import (
	"context"
	"encoding/json"
	"github.com/sirupsen/logrus"
	"strings"
	"time"
)

const (
	Method   = "method"
	Args     = "args"
	Cost     = "cost_ms"
	Response = "response"
	Error    = "error"
)

func WhenMySQL(ctx context.Context, method string, args ...any) (logrus.Fields, func(any, *error)) {
	fields := logrus.Fields{
		Method: method,
		Args:   formatMySQLArgs(args),
	}
	strat := time.Now()
	return fields, func(resp any, err *error) {
		level, msg := logrus.InfoLevel, "mysql_success"
		fields[Cost] = time.Since(strat).Milliseconds()
		fields[Response] = resp
		if err != nil && (*err != nil) {
			level, msg = logrus.WarnLevel, "mysql_error"
			fields[Error] = (*err).Error()
		}
		logrus.WithContext(ctx).WithFields(fields).Logf(level, "%s", msg)
	}
}

func formatMySQLArgs(args []any) string {
	var item []string
	for _, arg := range args {
		item = append(item, formatMySQLArg(arg))
	}
	return strings.Join(item, "||")
}

func formatMySQLArg(arg any) string {
	switch v := arg.(type) {
	case string:
		return v
	default:
		bytes, err := json.Marshal(arg)
		if err != nil {
			return "unsupported type in formatMySQLArg||err=" + err.Error()
		}
		return string(bytes)
	}
}
