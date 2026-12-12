package main

import "github.com/koicro/harness/evaluation/internal/evalutil"

// 共通部品の短い名前。
type Result = evalutil.Result

var (
	Sh         = evalutil.Sh
	mustSh     = evalutil.MustSh
	CopyTree   = evalutil.CopyTree
	copyFile   = evalutil.CopyFile
	exists     = evalutil.Exists
	tail       = evalutil.Tail
	tailRunes  = evalutil.TailRunes
	truthy     = evalutil.Truthy
	jsonString = evalutil.JSONString
	pyBool     = evalutil.PyBool
	pyList     = evalutil.PyList
)
