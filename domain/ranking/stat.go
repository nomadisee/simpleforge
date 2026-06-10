package ranking

type Stat string

func NewStat(name string) Stat {
	return Stat(name)
}

func (s Stat) String() string {
	return string(s)
}
