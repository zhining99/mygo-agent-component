package previews

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/catalog"
)

func TestEveryGalleryItemHasLivePreview(t *testing.T) {
	for _, entry := range catalog.Gallery {
		name := entry.Name
		fn := Make(name)
		if fn == nil {
			t.Errorf("no preview registered for %s", name)
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("preview %s panicked: %v", name, r)
				}
			}()
			tt := ui.NewTester(func() {
				ui.Column().Children(fn)
			}, 360, 220)
			defer tt.Close()
			if u := tt.Untracked(); len(u) > 0 {
				t.Errorf("preview %s has untracked reads: %v", name, u)
			}
			if len(tt.Texts()) == 0 {
				t.Errorf("preview %s made no visible elements", name)
			}
		}()
	}
	if got, want := len(Names()), len(catalog.Gallery); got != want {
		t.Errorf("registered %d previews, want %d", got, want)
	}
}
