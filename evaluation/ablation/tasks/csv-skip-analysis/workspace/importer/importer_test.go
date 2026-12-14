package importer

import (
	"strings"
	"testing"
)

func TestImport(t *testing.T) {
	res, err := Import(strings.NewReader("id,name,plan\n1,Aoki,free\n2,Baba,paid\n"))
	if err != nil || res.Count != 2 || res.Members[1].Name != "Baba" {
		t.Fatalf("Import = %+v, %v", res, err)
	}
}
