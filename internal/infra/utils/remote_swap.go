package utils

import (
	"fmt"
	"sync"
)

type ConnsPoll struct {
	Conns sync.Map
}

type ConnEntity struct {
	Host       string
	SftpClient *SftpClient
}

func NewConnsPoll() *ConnsPoll {
	return &ConnsPoll{}
}
func (r *ConnsPoll) GetConn(host string) (*ConnEntity, error) {
	if conn, ok := r.Conns.Load(host); ok {
		return conn.(*ConnEntity), nil
	}
	return nil, fmt.Errorf("host %s not found", host)
}

func CreateConnEntity(host, port, username, password string) *ConnEntity {
	sftpClient := NewSftpClient(SftpConfig{
		Host:     host,
		Port:     port,
		User:     username,
		Password: password,
		retry:    3,
	})

	return &ConnEntity{
		host,
		sftpClient,
	}
}

func (r *ConnsPoll) AddConn(host string, conn *ConnEntity) {
	r.Conns.Store(host, conn)
}

func (r *ConnsPoll) CloseConn(host string) {
	if conn, ok := r.Conns.Load(host); ok {
		conn.(*ConnEntity).SftpClient.Close()
		r.Conns.Delete(host)
	}
}

func (r *ConnsPoll) InitPool(hosts []string, port, username, password string) {
	for _, host := range hosts {
		ce := CreateConnEntity(host, port, username, password)
		r.AddConn(host, ce)
	}
}
