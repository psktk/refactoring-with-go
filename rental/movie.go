package rental

type Movie interface {
	Title() string
}

type Regular struct {
	title string
}

func NewRegular(title string) Regular {
	return Regular{title: title}
}

func (r Regular) Title() string { return r.title }

type NewRelease struct {
	title string
}

func NewNewRelease(title string) NewRelease {
	return NewRelease{title: title}
}

func (n NewRelease) Title() string { return n.title }

type Children struct {
	title string
}

func NewChildren(title string) Children {
	return Children{title: title}
}

func (c Children) Title() string { return c.title }
