package fsm

type Messenger interface {
	SendMessageToUser(text []string, buttonsList [][]string) error
	SendMessageToSupport(text []string, buttonsList [][]string) error
}
