package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// selftestCommand は task_board の既存の提出物（初回版）を撮り、筋書きが失敗なしに通ることを確かめる。
// 2つとも公開操作の検査に合格した提出物なので、筋書きが通らなければ筋書きの側の誤りである。
func selftestCommand(args []string) error {
	out, err := os.MkdirTemp("", "visual-selftest-")
	if err != nil {
		return err
	}
	if len(args) > 0 {
		out = args[0]
	} else {
		defer os.RemoveAll(out)
	}
	failed := 0
	for _, arm := range []string{"control", "harness"} {
		workspace := filepath.Join(Evaluation(), "task_board", arm, "original")
		result, err := CaptureWorkspace(workspace, filepath.Join(out, arm))
		if err != nil {
			return err
		}
		want := len(States) * len(Viewports)
		status := "PASS"
		if len(result.Shots) != want || len(result.Errors) > 0 {
			status = "FAIL"
			failed++
		}
		fmt.Printf("%s %s: %d/%d 枚、失敗した操作 %d\n", status, arm, len(result.Shots), want, len(result.Errors))
		for _, e := range result.Errors {
			fmt.Println("  " + e)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d 件の提出物を筋書きどおりに撮れなかった", failed)
	}
	return nil
}
