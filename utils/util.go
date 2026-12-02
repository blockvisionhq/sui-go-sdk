package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/block-vision/sui-go-sdk/models"
	"github.com/mr-tron/base58"
	"golang.org/x/crypto/blake2b"
)

func NormalizeSuiAddress(input string) models.SuiAddress {
	addr := strings.ToLower(string(input))
	if strings.HasPrefix(addr, "0x") {
		addr = addr[2:]
	}

	// A Sui address is at most 32 bytes (64 hex digits). Only left-pad when the
	// input is shorter; padding an over-length value would make 64-len(addr)
	// negative and panic strings.Repeat ("negative Repeat count").
	if len(addr) < 64 {
		addr = strings.Repeat("0", 64-len(addr)) + addr
	}
	return models.SuiAddress("0x" + addr)
}

func IsValidSuiAddress(addr models.SuiAddress) bool {
	s := strings.ToLower(string(addr))
	s = strings.TrimPrefix(s, "0x")

	// A Sui address is a non-empty, hex-encoded value of at most 32 bytes
	// (64 hex digits). Reject anything longer or containing non-hex characters.
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func PrettyPrint(v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		fmt.Println(v)
		return
	}

	var out bytes.Buffer
	err = json.Indent(&out, b, "", "  ")
	if err != nil {
		fmt.Println(v)
		return
	}

	fmt.Println(out.String())
}

func IsFieldNonEmpty(v interface{}, fieldName string) bool {
	rv := reflect.ValueOf(v)

	field := rv.FieldByName(fieldName)

	if !field.IsValid() {
		return false
	}

	return !field.IsZero()
}

// GetTxDigest get transaction digest from tx bytes in base64
func GetTxDigest(txBytesB64 string) (string, error) {

	txBytes, err := base64.StdEncoding.DecodeString(txBytesB64)
	if err != nil {
		return "", err
	}

	return GetTxDigestFromBytes(txBytes)
}

// GetTxDigestFromBytes get transaction digest from tx bytes
func GetTxDigestFromBytes(txBytes []byte) (string, error) {
	typedData, err := hashTypedData("TransactionData", txBytes)
	if err != nil {
		return "", err
	}

	return base58.Encode(typedData), nil
}

func hashTypedData(typeTag string, data []byte) ([]byte, error) {
	// Convert typeTag to bytes and append "::"
	typeTagBytes := []byte(typeTag + "::")

	// Create a new byte array to hold typeTagBytes and data
	dataWithTag := append(typeTagBytes, data...)

	// Perform BLAKE2b hashing with a digest size of 32 bytes
	hash, err := blake2b.New(32, nil)
	if err != nil {
		return nil, err
	}

	_, err = hash.Write(dataWithTag)
	if err != nil {
		return nil, err
	}

	return hash.Sum(nil), nil
}
