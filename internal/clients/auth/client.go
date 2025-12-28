package auth

import "context"

// Client — интерфейс, через который playlist-service будет валидировать токен.
// На этапе 1 реальной сети тут нет: будет NoopClient.
// На этапе 4 подключим реальный gRPC-клиент, который будет реализовывать этот интерфейс.
type Client interface {
	Validate(ctx context.Context, token string) (userID string, err error)
}
