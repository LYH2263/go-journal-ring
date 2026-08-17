package ringlog
type Log struct { buf []string; head, tail, cap int }
func New(cap int) *Log { return &Log{buf: make([]string, cap), cap: cap} }
func (l *Log) Len() int {
	if l.head >= l.tail { return l.head - l.tail }
	return l.cap - l.tail + l.head
}
func (l *Log) Append(msg string) bool {
	if l.Len() >= l.cap { return false }
	l.buf[l.head%l.cap] = msg
	l.head++
	return true
}
func (l *Log) Read() (string, bool) {
	if l.tail == l.head { return "", false }
	msg := l.buf[l.tail%l.cap]
	l.tail++
	return msg, true
}
