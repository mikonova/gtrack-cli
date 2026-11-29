package uplink

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"gtrack-cli/tracker"
	"gtrack-cli/uplink/protocol/headers/category"
	"gtrack-cli/uplink/protocol/headers/types"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

const GLOBAL_DEADLINE = time.Second * 30

func SyncOnce(remote, trackerPath string) error {
	files, err := tracker.GetFor(trackerPath, remote)
	if err != nil {
		return err
	}
	conn, err := net.Dial("tcp", remote)
	if err != nil {
		return fmt.Errorf("err: unable to connect to a remote: %w\n", err)
	}

	for _, v := range files {
		for {
			hash, fileLen, err := getCheckSum(v)
			if err != nil && errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("err: file doesnt exist anymore, nothing to sync: %w", err)
			} else if err != nil {
				return fmt.Errorf("err: unable to get hash")
			}

			buf := [514]byte{}

			buf[0] = category.REQ_TO_SEND
			err = conn.SetWriteDeadline(time.Now().Add(GLOBAL_DEADLINE))
			if err != nil {
				return fmt.Errorf("err: couldn't set a deadline: %w\n", err)
			}
			_, err = conn.Write(buf[:])
			if err != nil {
				return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
			}

			err = conn.SetReadDeadline(time.Now().Add(GLOBAL_DEADLINE * 2))
			if err != nil {
				return fmt.Errorf("err: couldn't set a deadline: %w\n", err)
			}
			_, err = io.ReadFull(conn, buf[:])
			if err != nil {
				return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
			}
			if buf[1] != types.OP_SUCCESS || buf[0] != category.INFO {
				return fmt.Errorf("err: unexpected responce from %s\n", conn.RemoteAddr().String())
			}

			buf[0] = category.INFO
			buf[1] = types.HEADER

			copy(buf[2:], hash)

			nameLen := len(v)

			binary.LittleEndian.PutUint64(buf[34:42], uint64(nameLen))
			binary.LittleEndian.PutUint64(buf[42:50], uint64(fileLen))

			err = conn.SetWriteDeadline(time.Now().Add(GLOBAL_DEADLINE))
			if err != nil {
				return fmt.Errorf("err: couldn't set a deadline: %w\n", err)
			}
			_, err = conn.Write(buf[:])
			if err != nil {
				return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
			}

			err = conn.SetReadDeadline(time.Now().Add(GLOBAL_DEADLINE * 2))
			if err != nil {
				return fmt.Errorf("err: couldn't set a deadline: %w\n", err)
			}

			_, err = io.ReadFull(conn, buf[:])
			if err != nil {
				return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
			}
			if buf[0] == category.REQ_TO_REPEAT && buf[1] == types.HEADER {
				continue
			}
			if buf[1] != types.OP_SUCCESS || buf[0] != category.INFO {
				return fmt.Errorf("err: unexpected responce from %s\n", conn.RemoteAddr().String())
			}

			buf[0] = category.DATA
			buf[1] = types.NAME
			reader := strings.NewReader(v)

			for _, err = reader.Read(buf[2:]); err != nil; {
				err = conn.SetWriteDeadline(time.Now().Add(GLOBAL_DEADLINE))
				if err != nil {
					return fmt.Errorf("err: couldn't set a deadline: %w\n", err)
				}
				_, err = conn.Write(buf[:])
				if err != nil {
					return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
				}

				_, err = io.ReadFull(conn, buf[:])
				if err != nil {
					return fmt.Errorf("err: exceeded deadline for remote %s: %w\n", conn.RemoteAddr().String(), err)
				}
				// TODO: check if it has a repeat mechanism for name and file itself
				// if buf[0] == category.REQ_TO_REPEAT && buf[1] == types.HEADER {
				// 	continue
				// }
				if buf[1] != types.OP_SUCCESS || buf[0] != category.INFO {
					return fmt.Errorf("err: unexpected responce from %s\n", conn.RemoteAddr().String())
				}
			}
		}
	}
}

// TODO: finish file receiving + check the server for potential missed pings in recvFile()
// FIXME: add pings to the server

func getCheckSum(path string) (hash []byte, fileLen int64, err error) {

	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return
	}
	fileLen = info.Size()

	sha := sha256.New()
	n, err := io.Copy(sha, file)
	if err != nil {
		return
	}
	log.Printf("info: created hash from %d bytes\n", n)
	return sha.Sum(nil), fileLen, nil
}
