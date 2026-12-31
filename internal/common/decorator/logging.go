package decorator

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"strings"

	"app.ddd/internal/common/trace"
)

func generateActionName(value any) string {
	return strings.Split(reflect.TypeOf(value).String(), ".")[1]
}

func emitAction(ctx context.Context, kind, action string, value any, completed bool) {
	message := "Executing " + kind
	if completed {
		message = strings.ToUpper(kind[:1]) + kind[1:] + " executed successfully"
	}
	slog.DebugContext(ctx, message,
		"traceId", trace.GetTraceId(ctx),
		kind, action,
		kind+"_body", fmt.Sprintf("%#v", value),
	)
}
