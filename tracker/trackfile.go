package tracker

import (
	"errors"
	"fmt"
	"gtrack-cli/uplink/protocol/headers/category"
	"gtrack-cli/uplink/protocol/headers/types"
	"net"
	"os"
	"slices"
	"time"

	"github.com/BurntSushi/toml"
)

// Checks whether remote name is correct and adds it
func AddRemote(remote, trackerPath string) (bool, error) {
	if !probeRemote(remote) {
		return false, fmt.Errorf("err: connection string is not valid")
	}

	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return true, err
	}

	if _, exists := bufferMap[remote]; exists {
		return true, fmt.Errorf("err: remote already added")
	} else {
		bufferMap[remote] = nil
		file, err := os.Create(trackerPath)
		if err != nil {
			return true, fmt.Errorf("err: Couldn't open the tracking file: %w\n", err)
		}
		defer file.Close()

		encoder := toml.NewEncoder(file)
		err = encoder.Encode(bufferMap)
		if err != nil {
			return true, fmt.Errorf("err: Couldn't encode data to toml and write: %w\n", err)
		}
	}
	return true, nil
}

// Removes a server key with all its values
func RemoveRemote(remote, trackerPath string) error {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return err
	}

	delete(bufferMap, remote)
	file, err := os.Create(trackerPath)
	if err != nil {
		return fmt.Errorf("err: Couldn't open the tracking file: %w\n", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	err = encoder.Encode(bufferMap)
	if err != nil {
		return fmt.Errorf("err: Couldn't encode data to toml and write: %w\n", err)
	}
	return nil
}

// Adds an entry to a server key. If there's no such server, it probes and creates one
func AddOnce(trackerPath, node, remote string) error {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return err
	}

	if val, exists := bufferMap[remote]; !exists {
		isCorrect, err := AddRemote(remote, trackerPath)
		if err != nil {
			return err
		}
		if !isCorrect {
			return fmt.Errorf("err: connection string is not valid")
		}

	} else if val == nil {
		bufferMap[remote] = make([]string, 0, 1)
		bufferMap[remote] = append(bufferMap[remote], node)
		slices.Sort(bufferMap[remote])
	} else {
		bufferMap[remote] = append(bufferMap[remote], node)
		slices.Sort(bufferMap[remote])
	}

	file, err := os.Create(trackerPath)
	if err != nil {
		return fmt.Errorf("err: couldn't create the tracking file: %w\n", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	err = encoder.Encode(bufferMap)
	if err != nil {
		return fmt.Errorf("err: Couldn't encode data to toml and write: %w\n", err)
	}
	return nil
}

// Removes a single entry from a single remote
func RemoveOnce(trackerPath, remote, node string) error {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return err
	}

	if _, exists := bufferMap[remote]; exists {
		n, isFound := slices.BinarySearch(bufferMap[remote], node)
		if isFound {
			formattedSl := slices.Delete(bufferMap[remote], n, n)
			bufferMap[remote] = formattedSl
		}
	} else {
		fmt.Printf("warn: nothing to remove from remote from remote: %s", remote)
	}
	return nil
}

// Get all entries per a single remote
func GetFor(trackerPath, remote string) ([]string, error) {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return nil, err
	}
	if bufferMap[remote] == nil {
		err = errors.New("err: remote not found")
		return nil, fmt.Errorf("%w\n", err)
	}
	return bufferMap[remote], nil
}

// Add an entry to all remotes
func AddToAll(trackerPath, node string) error {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return err
	}

	for k := range bufferMap {
		if bufferMap[k] == nil {
			bufferMap[k] = make([]string, 0, 1)
		}
		bufferMap[k] = append(bufferMap[k], node)
		slices.Sort(bufferMap[k])
	}

	file, err := os.Create(trackerPath)
	if err != nil {
		return fmt.Errorf("err: couldn't create the tracking file: %w\n", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	err = encoder.Encode(bufferMap)
	if err != nil {
		return fmt.Errorf("err: Couldn't encode data to toml and write: %w\n", err)
	}
	return nil
}

// Remove a single entry from all remotes
func RemoveFromAll(trackerPath, node string) error {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return err
	}

	for k := range bufferMap {
		if bufferMap[k] == nil {
			continue
		}
		n, isFound := slices.BinarySearch(bufferMap[k], node)
		if isFound {
			bufferMap[k] = slices.Delete(bufferMap[k], n, n)
		}
	}

	file, err := os.Create(trackerPath)
	if err != nil {
		return fmt.Errorf("err: couldn't create the tracking file: %w\n", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	err = encoder.Encode(bufferMap)
	if err != nil {
		return fmt.Errorf("err: Couldn't encode data to toml and write: %w\n", err)
	}

	return nil
}

// Get a full map with all remotes and values
func GetAll(trackerPath string) (map[string][]string, error) {
	var bufferMap map[string][]string = make(map[string][]string)
	err := decodeToml(trackerPath, &bufferMap)
	if err != nil {
		return nil, err
	}
	return bufferMap, nil
}

func decodeToml(trackerPath string, destMap *map[string][]string) error {
	for {
		_, err := toml.DecodeFile(trackerPath, destMap)
		if err != nil {
			if !errors.Is(os.ErrNotExist, err) {
				return fmt.Errorf("err: couldn't read the tracking file: %w\n", err)
			}
			file, err := os.Create(trackerPath)
			if err != nil {
				return fmt.Errorf("err: couldn't create the tracking file: %w\n", err)
			}
			file.Close()
			continue
		}
		break
	}
	return nil
}

func probeRemote(connString string) bool {
	if conn, err := net.Dial("tcp", connString); err != nil {
		return false
	} else {
		go func() {
			buf := [2]byte{category.INFO, types.ABORT_CONN}
			conn.SetWriteDeadline(time.Now().Add(time.Second * 10))
			conn.Write(buf[:])
			conn.Close()
		}()
		return true
	}
}
