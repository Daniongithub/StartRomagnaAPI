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
		return fmt.Errorf("Connect to GTFS FTP server: %w", err)
	}
	defer client.Quit()

	if err := client.Login(config.FTP_USERNAME, config.FTP_PASSWORD); err != nil {
		// The server's login response may include credential details.
		if status, ok := errors.AsType[*textproto.Error](err); ok {
			return fmt.Errorf("GTFS FTP login failed with status %d", status.Code)
		}
		return fmt.Errorf("GTFS FTP login failed")
	}
	response, err := client.Retr(path)
	if err != nil {
		return fmt.Errorf("Retrieve GTFS file %s: %w", path, err)
	}

	readErr := read(response)
	if err := response.Close(); err != nil {
		return errors.Join(readErr, fmt.Errorf("Complete GTFS FTP transfer for %s: %w", path, err))
	}
	return readErr
}
