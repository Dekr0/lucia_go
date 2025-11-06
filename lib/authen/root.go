package authen

const ID_ENTROPY = 24 * 8
const ID_ENTROPY_DISCARD  = 3

const SECRET_ENTROPY = 24 * 8
const SECRET_ENTROPY_DISCARD  = 3

const SESSION_EXPIRES_IN_SEC = 4

const SessionWithToken struct {
	Session sqlc.UserlessSession
	Token   string
}

func CreateSession(
	ctx
)
