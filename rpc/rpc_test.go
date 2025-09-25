package rpc_test

import (
	"testing"

	"github.com/AlieNoori/educationallsp/rpc"
)

type EncodingExample struct {
	Testing bool
}

func TestEncodeMessage(t *testing.T) {
	expected := "Content-Length: 16\r\n\r\n{\"Testing\":true}"
	actual := rpc.EncodeMessage(EncodingExample{Testing: true})
	if expected != actual {
		t.Fatalf("Expected %q - Got %q\n", expected, actual)
	}
}

func TestDecodeMessage(t *testing.T) {
	incomingMessage := "Content-Length: 15\r\n\r\n{\"method\":\"hi\"}"
	method, content, err := rpc.DecodeMessage([]byte(incomingMessage))
	contentLngth := len(content)
	if err != nil {
		t.Fatal(err)
	}

	if contentLngth != 15 {
		t.Fatalf("Expected: 16 Got: %d", contentLngth)
	}

	if method != "hi" {
		t.Fatalf("Expected: \"hi\" Got: %s", method)
	}
}

func TestSplit(t *testing.T) {
	incomingMessage := "Content-Length: 15\r\n\r\n{\"method\":\"hi\"}"
	advance, token, err := rpc.Split([]byte(incomingMessage), false)
	if err != nil {
		t.Fatalf("Expected error to be nil but got %s", err)
	}

	if advance != len(incomingMessage) {
		t.Fatalf("Expected: %d Got:%d\n", len(incomingMessage), advance)
	}

	if string(token) != "Content-Length: 15\r\n\r\n{\"method\":\"hi\"}" {
		t.Fatalf("Expected: %s Got:%s\n", incomingMessage, token)
	}
}
