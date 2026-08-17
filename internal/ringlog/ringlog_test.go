package ringlog_test
import ("testing"; "github.com/LYH2263/go-journal-ring/internal/ringlog")
func TestNoOverwriteUnread(t *testing.T) {
	l := ringlog.New(2)
	l.Append("a"); l.Append("b")
	if l.Append("c") { t.Fatal("should be full") }
	m, ok := l.Read()
	if !ok || m != "a" { t.Fatalf("got=%q", m) }
}
