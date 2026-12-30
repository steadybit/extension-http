// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package main

import "testing"

func TestThrowawayFailsOnPurpose(t *testing.T) {
	t.Fatal("throwaway failure to see how a skipped job is displayed")
}
