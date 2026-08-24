// Copyright (C) 2026 Google Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package android

import (
	"testing"

	"github.com/google/gapid/core/assert"
	"github.com/google/gapid/core/log"
)

func TestFtraceEnablePathsPrefersDebugFSBeforeAndroid11(t *testing.T) {
	ctx := log.Testing(t)
	paths := ftraceEnablePaths(29)
	assert.For(ctx, "len").That(len(paths)).Equals(2)
	assert.For(ctx, "preferred").That(paths[0]).Equals(ftraceEnableDebugFS)
	assert.For(ctx, "fallback").That(paths[1]).Equals(ftraceEnableTracingFS)
}

func TestFtraceEnablePathsPrefersTracingFSFromAndroid11(t *testing.T) {
	ctx := log.Testing(t)
	paths := ftraceEnablePaths(30)
	assert.For(ctx, "preferred").That(paths[0]).Equals(ftraceEnableTracingFS)
	assert.For(ctx, "fallback").That(paths[1]).Equals(ftraceEnableDebugFS)
}

func TestIsFtraceEnabledValue(t *testing.T) {
	ctx := log.Testing(t)
	assert.For(ctx, "enabled").That(isFtraceEnabledValue("1")).Equals(true)
	assert.For(ctx, "trimmed").That(isFtraceEnabledValue("1\n")).Equals(true)
	assert.For(ctx, "disabled").That(isFtraceEnabledValue("0")).Equals(false)
	assert.For(ctx, "permission").That(isFtraceEnabledValue("cat: Permission denied")).Equals(false)
	assert.For(ctx, "empty").That(isFtraceEnabledValue("")).Equals(false)
}

func TestIsFtraceReadableValue(t *testing.T) {
	ctx := log.Testing(t)
	assert.For(ctx, "zero").That(isFtraceReadableValue("0")).Equals(true)
	assert.For(ctx, "one").That(isFtraceReadableValue(" 1 ")).Equals(true)
	assert.For(ctx, "denied").That(isFtraceReadableValue("Permission denied")).Equals(false)
	assert.For(ctx, "missing").That(isFtraceReadableValue("No such file or directory")).Equals(false)
}
