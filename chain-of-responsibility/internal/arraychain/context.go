package arraychain

type Request struct {
	Path   string
	User   string
	Action string
}

type Response struct {
	StatusCode int
	Message    string
}

type Context struct {
	Request  Request
	Response Response
	values   map[string]string
}

func NewContext(req Request) *Context {
	return &Context{
		Request: req,
		Response: Response{
			StatusCode: 200,
			Message:    "ok",
		},
		values: make(map[string]string),
	}
}

func (c *Context) SetValue(key string, value string) {
	c.values[key] = value
}

func (c *Context) GetValue(key string) (string, bool) {
	val, ok := c.values[key]
	return val, ok
}
