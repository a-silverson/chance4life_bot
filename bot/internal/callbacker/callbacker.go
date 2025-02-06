package callbacker

import "strings"

type Design struct {
	Request Request
	Result  Result
}

type Result string
type Request string

func (r Request) String() string {
	return string(r)
}

func (r Result) String() string {
	return string(r)
}

const OK Result = "OK"
const Decline Result = "Decline"

const Withdrawal = "withdrawal-request"
const Refund = "refund-request"

func BuildCallbacker(request Request, result Result) string {
	return request.String() + "|" + result.String()
}

func ParseCallbacker(callbacker string) Design {
	design := Design{}
	sl := strings.Split(callbacker, "|")
	design.Request = Request(sl[0])
	design.Result = Result(sl[1])
	return design
}
