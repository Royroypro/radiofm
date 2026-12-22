package nowplaying

import "testing"

// XML real de Jazler RadioStar 2 de Barranca en satélite (22/12/2026).
const barrancaSatelite = `<Schedule System="Jazler">
<Event status="happening" startTime="03:31:53" eventType="rebroadcast">
<Announcement Display="Sorry, this service is not available at the moment."/>
<Song title="">
<Artist name=""> </Artist>
<Jazler ID=""/>
<PlayLister ID=""/>
<Media runTime=""/>
<Expire Time=""/>
</Song>
</Event>
</Schedule>`

func TestModeJazler(t *testing.T) {
	tr, ok := Parse([]byte(barrancaSatelite))
	if !ok || tr.IsSong || tr.Kind != "rebroadcast" || Mode(tr) != ModeSatellite {
		t.Fatalf("satélite real: %+v ok=%v modo=%q", tr, ok, Mode(tr))
	}
	for kind, want := range map[string]string{"idle": ModeIdle, "": ModeIdle, "spot": ModeBreak, "jingle": ModeBreak, "satellite": ModeSatellite} {
		if got := Mode(Track{Kind: kind}); got != want {
			t.Errorf("Mode(%q) = %q; quería %q", kind, got, want)
		}
	}
	if Mode(Track{Title: "Grupo 5 - Motor y motivo", IsSong: true, Kind: "song"}) != ModeMusic {
		t.Error("una canción es música")
	}
	if tr, _ := Parse([]byte("Sorry, this service is not available at the moment.")); tr.IsSong {
		t.Error("el aviso de Jazler en NowOnAir.txt no es una canción")
	}
}
