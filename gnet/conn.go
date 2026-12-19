package gnet

import (
	"bufio"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

// SafeConn обертка над net.Conn, позволяет использовать Peek для неблокирующего чтения данных
type SafeConn struct {
	net.Conn
	br *bufio.Reader

	closeOnce sync.Once
	closeErr  error
}

// NewSafeConn создает обертку над соединением.
func NewSafeConn(c net.Conn, buffSize ...int) *SafeConn {
	size := 4096
	if len(buffSize) != 0 {
		size = buffSize[0]
	}
	return &SafeConn{
		Conn: c,
		br:   bufio.NewReaderSize(c, size),
	}
}

// Read читает из буфера (reader), сохраняя корректный порядок данных
func (s *SafeConn) Read(p []byte) (int, error) {
	return s.br.Read(p)
}

// Peek читает данные из буфера без блокировки и без извлечения данных из потока
func (s *SafeConn) Peek(n int) ([]byte, error) {
	return s.br.Peek(n)
}

// Discard удаляет n байт из буфера, не извлекая их из потока
func (s *SafeConn) Discard(n int) (int, error) {
	return s.br.Discard(n)
}

// Close закрывает соединение с гарантией, что оно будет закрыто только один раз
func (s *SafeConn) Close() error {
	s.closeOnce.Do(func() {
		s.closeErr = s.Conn.Close()
	})
	return s.closeErr
}

// IsClosed выполняет неблокирующую проверку, закрыто ли соединение.
// Использует Peek(1), не нарушая поток данных.
// Функция меняет делайн на чтение, поэтому после её работы необходимо либо его сбросить, либо установить преждний.
func (s *SafeConn) IsClosed(timeout time.Duration) (bool, error) {
	_ = s.Conn.SetReadDeadline(time.Now().Add(timeout))
	n, err := s.br.Peek(1)

	if err != nil {
		if errors.Is(err, io.EOF) {
			if len(n) > 0 {
				return false, nil // Открыто, так как есть данные
			}
			return true, nil // Закрыто
		}
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return false, nil // Открыто, нет данных
		}
		return true, err // Другая ошибка
	}
	return false, nil // Открыто
}

func (s *SafeConn) Unwrap() net.Conn {
	return s.Conn
}
