package engine

import "testing"

func TestM8UnknownHistoryIsNotZero(t *testing.T) {
	for _, score := range []int{20, 60, 80} {
		in := LifecycleInput{Score:score, PreviouslyCold:true, Velocity:.2, HistoryUnknown:true}
		if got:=Lifecycle(in);got!="EMERGING"{t.Fatalf("score %d: %s",score,got)}
		if got:=LifecycleWithThresholds(in,DefaultLifecycleThresholds());got!="EMERGING"{t.Fatal(got)}
	}
	if got:=Lifecycle(LifecycleInput{Score:90,Velocity:.9,SourceBreadth:.8,HistoryUnknown:true});got!="BREAKING"{t.Fatal(got)}
	if got:=Lifecycle(LifecycleInput{Score:70,PreviousScore:0,PreviouslyCold:true,Velocity:.8});got!="RESURFACING"{t.Fatal(got)}
}

func TestM8CalibrationBounds(t *testing.T) {
	base:=DefaultLifecycleThresholds()
	for _, v:=range [][3]int{{49,90,95},{50,95,90},{50,-1,90},{50,90,101}} {
		if got:=CalibratedThresholds(v[0],v[1],v[2]);got!=base{t.Fatalf("invalid calibration: %+v",got)}
	}
	got:=CalibratedThresholds(50,100,100)
	if got.Breaking!=100 || got.Peaking!=95 || got.Rising!=95 || got.Resurface!=55 {t.Fatalf("threshold ordering: %+v",got)}
}
