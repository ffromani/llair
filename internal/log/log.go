// SPDX-License-Identifier: Apache-2.0

package log

import (
	"io"
	"log"
)

var lh Logger = Background(io.Discard)

type Logger interface {
	Printf(format string, v ...any)
}

func Default() Logger {
	return lh
}

func SetDefault(lg Logger) {
	lh = lg
}

type stdLogger struct {
	lh *log.Logger
}

func (sl stdLogger) Printf(format string, v ...any) {
	sl.lh.Printf(format, v...)
}

func Background(w io.Writer) Logger {
	return stdLogger{
		lh: log.New(w, "debug>: ", log.LstdFlags|log.Lmsgprefix),
	}
}
