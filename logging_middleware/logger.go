package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LogRequest struct {
	Stack   string `json:"stack"`
	Level   string `json:"level"`
	Package string `json:"package"`
	Message string `json:"message"`
}

func Log(stack, level, pkg, message string) error {
	logBody := LogRequest{
		Stack:   stack,
		Level:   level,
		Package: pkg,
		Message: message,
	}
	jsonData, err := json.Marshal(logBody)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(
		"POST",
		"http://4.224.186.213/evaluation-service/logs",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return err
	}
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJNYXBDbGFpbXMiOnsiYXVkIjoiaHR0cDovLzIwLjI0NC41Ni4xNDQvZXZhbHVhdGlvbi1zZXJ2aWNlIiwiZW1haWwiOiJrcmlzaG5hLjIzYjAyMzEwMzVAYWJlcy5hYy5pbiIsImV4cCI6MTc4MDk4ODA1MCwiaWF0IjoxNzgwOTg3MTUwLCJpc3MiOiJBZmZvcmQgTWVkaWNhbCBUZWNobm9sb2dpZXMgUHJpdmF0ZSBMaW1pdGVkIiwianRpIjoiNGVkOTg0NzEtMzBlMC00MDhkLTlhMDktMDZlN2Y2ZDVlZTM1IiwibG9jYWxlIjoiZW4tSU4iLCJuYW1lIjoia3Jpc2huYSB0eWFnaSIsInN1YiI6ImJlYmE0N2I1LTY1NTktNGYwMS05NzI0LTVkOTZhMTEyOTljNiJ9LCJlbWFpbCI6ImtyaXNobmEuMjNiMDIzMTAzNUBhYmVzLmFjLmluIiwibmFtZSI6ImtyaXNobmEgdHlhZ2kiLCJyb2xsTm8iOiIyMzAwMzIwMjMwMDM0IiwiYWNjZXNzQ29kZSI6ImNYdXFodCIsImNsaWVudElEIjoiYmViYTQ3YjUtNjU1OS00ZjAxLTk3MjQtNWQ5NmExMTI5OWM2IiwiY2xpZW50U2VjcmV0IjoiQUNEZWtYd1pLRUNBa25zbSJ9.klI2ZPqT8w4zAc_5VNiu9hfKXpxfAwjziJrI_OFAd-E"
	req.Header.Set(
		"Authorization",
		"Bearer "+token,
	)
	req.Header.Set(
		"Content-Type",
		"application/json",
	)
	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Status:", resp.Status)
	fmt.Println("Response:", string(body))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("request faile: %s", resp.Status)
	}
	return nil
}
