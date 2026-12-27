package network

import (
	"bufio"
	"net/http"
	"strconv"
	"strings"
)

func (c *Client) readEventStream(resp *http.Response, event string) (Response, error) {
	c.Emit(event, map[string]any{
		"type":    "response",
		"status":  resp.StatusCode,
		"headers": resp.Header,
	})

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	firstLine := true
	eventName := ""
	dataLines := []string{}
	lastID := ""
	var retry *int

	dispatch := func() {
		defer func() {
			eventName = ""
			dataLines = nil
			retry = nil
		}()

		if len(dataLines) == 0 {
			return
		}

		if eventName == "" {
			eventName = "message"
		}

		payload := map[string]any{
			"type":  "message",
			"event": eventName,
			"data":  strings.Join(dataLines, "\n"),
		}
		if lastID != "" {
			payload["id"] = lastID
		}
		if retry != nil {
			payload["retry"] = *retry
		}
		c.Emit(event, payload)
	}

	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if firstLine {
			line = strings.TrimPrefix(line, "\xef\xbb\xbf")
			firstLine = false
		}

		if line == "" {
			dispatch()
			continue
		}

		if strings.HasPrefix(line, ":") {
			continue
		}

		field, value, found := strings.Cut(line, ":")
		if !found {
			value = ""
		} else {
			value = strings.TrimPrefix(value, " ")
		}

		switch field {
		case "event":
			eventName = value
		case "data":
			dataLines = append(dataLines, value)
		case "id":
			if !strings.Contains(value, "\x00") {
				lastID = value
			}
		case "retry":
			retryValue, err := strconv.Atoi(value)
			if err == nil && retryValue >= 0 {
				retry = &retryValue
			}
		}
	}

	if err := scanner.Err(); err != nil {
		c.Emit(event, map[string]any{
			"type":  "error",
			"error": err.Error(),
		})
		return Response{}, err
	}

	dispatch()
	c.Emit(event, map[string]any{"type": "done"})
	return response(resp, ""), nil
}
