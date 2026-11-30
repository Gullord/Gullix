/*
   Copyright (C) 2026  X140J

   This program is free software: you can redistribute it and/or modify
   it under the terms of the GNU Affero General Public License as published by
   the Free Software Foundation, either version 3 of the License, or
   (at your option) any later version.

   This program is distributed in the hope that it will be useful,
   but WITHOUT ANY WARRANTY; without even the implied warranty of
   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
   GNU Affero General Public License for more details.

   You should have received a copy of the GNU Affero General Public License
   along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package JettyNat

import (
	"net"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

// QuicStreamConn 将 QUIC 流包装成标准库的 net.Conn
type QuicStreamConn struct {
	*quic.Stream
	Session *quic.Conn
}

func (q *QuicStreamConn) LocalAddr() net.Addr  { return q.Session.LocalAddr() }
func (q *QuicStreamConn) RemoteAddr() net.Addr { return q.Session.RemoteAddr() }
func (q *QuicStreamConn) SetDeadline(t time.Time) error {
	q.Stream.SetReadDeadline(t)
	q.Stream.SetWriteDeadline(t)
	return nil
}

// SetReadDeadline 和 SetWriteDeadline 可以直接复用底层 Stream 的方法

// singleConnListener serves one QUIC stream to gRPC and unblocks Accept on close.
type singleConnListener struct {
	conn      net.Conn
	available chan net.Conn
	done      chan struct{}
	closeOnce sync.Once
}

func NewSingleConnListener(c net.Conn) net.Listener {
	available := make(chan net.Conn, 1)
	available <- c
	return &singleConnListener{conn: c, available: available, done: make(chan struct{})}
}

func (s *singleConnListener) Accept() (net.Conn, error) {
	select {
	case <-s.done:
		return nil, net.ErrClosed
	case conn := <-s.available:
		return conn, nil
	}
}

func (s *singleConnListener) Close() error {
	var err error
	s.closeOnce.Do(func() {
		close(s.done)
		err = s.conn.Close()
	})
	return err
}

func (s *singleConnListener) Addr() net.Addr {
	return s.conn.LocalAddr()
}
