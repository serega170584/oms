package camunda

import "time"

type Config struct {
	// Деплоить только процессы с изменениями (пока только в кроне явно используется)
	// И в модуле камунды не фигурирует в использовании
	IsDeployChangedOnly bool
	// Хост камунды
	Address string
	// Логин пользователя в камунде
	APIUser string
	// Пароль пользователя в камунде
	APIPassword string
	// Максимальное количество заданий, которые можно получить за 1 запрос в camunda
	ProcessMaxTasks int
	// Таймаут для http клиента
	Timeout time.Duration
	// Время через которое таска вернется обработка в очередь на исполнение
	ProcessLockDuration time.Duration
	// Таймаут на получение таски методом long polling
	ProcessAsyncResponseTimeout time.Duration
}
