package httpbudget

import (
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

type m11ErrorReader struct{}
func (m11ErrorReader) Read([]byte) (int,error) { return 0,io.ErrUnexpectedEOF }

func TestM11ReadLimitBoundaries(t *testing.T) {
	for _,limit:=range []int64{-1,math.MinInt64,math.MaxInt64} {
		if _,err:=ReadAll(strings.NewReader(""),limit);!errors.Is(err,ErrInvalidReadLimit){t.Fatalf("limit %d: %v",limit,err)}
	}
	for _,tc:=range []struct{body string;limit int64;wantErr bool}{{"",0,false},{"a",0,true},{"abc",3,false},{"abcd",3,true}} {
		got,err:=ReadAll(strings.NewReader(tc.body),tc.limit)
		if tc.wantErr {if !errors.Is(err,ErrResponseTooLarge)||got!=nil{t.Fatalf("oversize: %q %v",got,err)}} else if err!=nil||string(got)!=tc.body{t.Fatalf("exact: %q %v",got,err)}
	}
	if _,err:=ReadAll(m11ErrorReader{},8);!errors.Is(err,io.ErrUnexpectedEOF){t.Fatal(err)}
}
