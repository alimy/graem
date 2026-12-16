package secure

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var cacheMagic = []byte("GRAEMCK1")

const cacheKeyLen = 32

func LoadOrCreateCacheKey(path string, protector []byte) ([]byte, error) {
	key, err := ReadCacheKey(path, protector)
	if err == nil {
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key = make([]byte, cacheKeyLen)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := WriteCacheKey(path, key, protector); err != nil {
		return nil, err
	}
	return key, nil
}

func ReadCacheKey(path string, protector []byte) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(data, cacheMagic) {
		if len(protector) == 0 {
			return nil, ErrLocked
		}
		if len(data) < len(cacheMagic)+nonceLen {
			return nil, errors.New("cache key is damaged")
		}
		nonce := data[len(cacheMagic) : len(cacheMagic)+nonceLen]
		key, err := open(protector, nonce, data[len(cacheMagic)+nonceLen:])
		if err != nil || len(key) != cacheKeyLen {
			return nil, errors.New("cache key cannot be decrypted")
		}
		return key, nil
	}
	if len(data) != cacheKeyLen {
		return nil, errors.New("cache key is damaged")
	}
	return data, nil
}

func WriteCacheKey(path string, key, protector []byte) error {
	if len(key) != cacheKeyLen {
		return errors.New("cache key must be 32 bytes")
	}
	var data []byte
	if len(protector) == 0 {
		data = append([]byte(nil), key...)
	} else {
		nonce := make([]byte, nonceLen)
		if _, err := rand.Read(nonce); err != nil {
			return err
		}
		sealed, err := seal(protector, nonce, key)
		if err != nil {
			return err
		}
		data = append(data, cacheMagic...)
		data = append(data, nonce...)
		data = append(data, sealed...)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".cache-key-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("write cache key: %w", err)
	}
	return nil
}
