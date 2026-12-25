package presenter

/*
The services that answer. OpenRouter serves both the pictures and the
clips, so one key of theirs is enough.
*/
const (
	OpenAI     = "openai"
	Meta       = "meta"
	OpenRouter = "openrouter"
)

/*
Where the services answer, without a slash at the end, when nothing else
is configured.
*/
const (
	OpenAIURL     = "https://api.openai.com/v1"
	MetaURL       = "https://api.meta.ai/v1"
	OpenRouterURL = "https://openrouter.ai/api/v1"
)

/*
Access is how to reach a model: the service, its address and the key. Own
is set when the key is the workspace's, so its service bills it and dimmi
does not.
*/
type Access struct {
	Service string
	URL     string
	Key     string
	Own     bool
}

/*
Configured reports whether there is a key.
*/
func (a Access) Configured() bool { return a.Key != "" }

/*
String names the service alone, so printing an access never leaks a key.
*/
func (a Access) String() string { return a.Service }

/*
GoString keeps the key out of %#v as well.
*/
func (a Access) GoString() string { return a.Service }
