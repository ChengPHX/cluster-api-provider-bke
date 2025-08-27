/******************************************************************
 * Copyright (c) 2024 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

/*
   Copyright @ 2021 bocloud <fushaosong@beyondcent.com>.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.

   Original file: https://gitee.com/bocloud-open-source/carina/blob/v0.9.1/utils/log/logger.go
*/

package log

import (
	"os"

	"github.com/onsi/ginkgo/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

const logPath = "/var/log/bke.log"

var SugareLogger *zap.SugaredLogger
var Encoder zapcore.Encoder

// logPath 日志文件路径
// logLevel 日志级别 debug/info/warn/error
// maxSize 单个文件大小,MB
// maxBackups 保存的文件个数
// maxAge 保存的天数， 没有的话不删除
// compress 压缩
// jsonFormat 是否输出为json格式
// AddCaller 显示调用者
// logInConsole 是否同时输出到控制台
func init() {
	hook := lumberjack.Logger{
		Filename:   logPath, // 日志文件路径
		MaxSize:    30,      // megabytes
		MaxBackups: 3,       // 最多保留300个备份
		Compress:   false,   // 是否压缩 disabled by default
	}

	hook.MaxAge = 1

	var syncer zapcore.WriteSyncer
	//if logInConsole {
	// syncer = zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(&hook))
	//} else {
	// syncer = zapcore.AddSync(&hook)
	//}

	if os.Getenv("container") == "true" {
		syncer = zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(&hook))
	} else if os.Getenv("test") == "true" {
		syncer = zapcore.AddSync(ginkgo.GinkgoWriter)
	} else {
		syncer = zapcore.AddSync(os.Stdout)
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "line",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,                   // 小写编码器
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"), // ISO8601 UTC 时间格式
		EncodeDuration: zapcore.SecondsDurationEncoder,                     //
		EncodeCaller:   zapcore.ShortCallerEncoder,                         // 全路径编码器
		EncodeName:     zapcore.FullNameEncoder,
	}

	Encoder = zapcore.NewConsoleEncoder(encoderConfig)

	level := zap.InfoLevel
	if os.Getenv("DEBUG") != "" {
		level = zap.DebugLevel
	}
	core := zapcore.NewCore(
		Encoder,
		syncer,
		level,
	)

	log := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	SugareLogger = log.Sugar()
}

func Debug(args ...interface{}) {
	SugareLogger.Debug(args...)
}

func Debugf(template string, args ...interface{}) {
	SugareLogger.Debugf(template, args...)
}

func Info(args ...interface{}) {
	SugareLogger.Info(args...)
}

func Infof(template string, args ...interface{}) {
	SugareLogger.Infof(template, args...)
}

func Warn(args ...interface{}) {
	SugareLogger.Warn(args...)
}

func Warnf(template string, args ...interface{}) {
	SugareLogger.Warnf(template, args...)
}

func Error(args ...interface{}) {
	SugareLogger.Error(args...)
}

func Errorf(template string, args ...interface{}) {
	SugareLogger.Errorf(template, args...)
}

func Panic(args ...interface{}) {
	SugareLogger.Panic(args...)
}

func Panicf(template string, args ...interface{}) {
	SugareLogger.Panicf(template, args...)
}

func Fatal(args ...interface{}) {
	SugareLogger.Fatal(args...)
}

func Fatalf(template string, args ...interface{}) {
	SugareLogger.Fatalf(template, args...)
}

func With(key string, value interface{}) *zap.SugaredLogger {
	return SugareLogger.With(key, value)
}

func Named(name string) *zap.SugaredLogger {
	return SugareLogger.Named(name)
}

func WriteTo() {
}
