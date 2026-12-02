package gtfs

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"time"

	"startromagnaapi/config"

	"github.com/jlaffaye/ftp"
)

var dialFTP = ftp.Dial

type ftpFeedError struct {
	stage     string
	cause     error
	hideCause bool
}

func (e *ftpFeedError) summary() string {
	if reply, ok := errors.AsType[*textproto.Error](e.cause); ok {
		return fmt.Sprintf("%s (FTP status %d)", e.stage, reply.Code)
	}
	if _, ok := errors.AsType[textproto.ProtocolError](e.cause); ok {
		return e.stage + " (invalid FTP response)"
	}
	if networkErr, ok := errors.AsType[net.Error](e.cause); ok && networkErr.Timeout() {
		return e.stage + " (timeout)"
	}
	return e.stage
}

func (e *ftpFeedError) Error() string {
	message := e.summary()
	// FTP reply text may contain credential details.
	_, hasReply := errors.AsType[*textproto.Error](e.cause)
	_, hasProtocolError := errors.AsType[textproto.ProtocolError](e.cause)
	if e.hideCause || hasReply || hasProtocolError {
		return message
	}
	return fmt.Sprintf("%s: %v", message, e.cause)
}

func (e *ftpFeedError) Unwrap() error { return e.cause }

// Read an FTP feed and check the final transfer status before publishing any data.
func readFTPFeed(path string, read func(io.Reader) error) error {
	deadline := time.Now().Add(2 * time.Minute)
	dialer := net.Dialer{Deadline: deadline}
	client, err := dialFTP(config.START_GTFS_FTP, ftp.DialWithDialFunc(func(network, address string) (net.Conn, error) {
		conn, err := dialer.Dial(network, address)
		if err != nil {
			return nil, err
		}
		if err := conn.SetDeadline(deadline); err != nil {
			conn.Close()
			return nil, err
		}
		return conn, nil
	}))
	if err != nil {
		return &ftpFeedError{stage: "GTFS FTP connection failed", cause: err}
	}
	defer client.Quit()

	if err := client.Login(config.FTP_USERNAME, config.FTP_PASSWORD); err != nil {
		return &ftpFeedError{stage: "GTFS FTP login failed", cause: err, hideCause: true}
	}
	response, err := client.Retr(path)
	if err != nil {
		return &ftpFeedError{stage: "FTP retrieval failed", cause: err}
	}

	readErr := read(response)
	if err := response.Close(); err != nil {
		return errors.Join(&ftpFeedError{stage: "FTP transfer completion failed", cause: err}, readErr)
	}
	return readErr
}
