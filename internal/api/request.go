package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/url"
	"strings"

	"github.com/whalesky-labs/wechatStore-sdk-golang/types"
)

type operation struct {
	method, path, token string
	query               []string
	file                string
	binary              bool
}

func (op operation) encode(params any, file *types.File) (url.Values, io.Reader, string, error) {
	query := make(url.Values)
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, nil, "", &ValidationError{Field: "params"}
	}
	if len(op.query) == 0 && op.file == "" && op.method == "POST" {
		return query, bytes.NewReader(raw), "application/json", nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return nil, nil, "", &ValidationError{Field: "params"}
	}
	urlUpload := string(fields["upload_type"]) == "1"
	for _, key := range op.query {
		// The URL variant of uploadec takes openid in its JSON body.
		if key == "openid" && op.file == "file" && urlUpload {
			continue
		}
		if v, ok := fields[key]; ok {
			query.Set(key, scalar(v))
			delete(fields, key)
		}
	}
	if op.method == "GET" {
		for key, v := range fields {
			query.Set(key, scalar(v))
		}
		return query, nil, "", nil
	}
	if op.file != "" {
		if urlUpload {
			if file != nil {
				return nil, nil, "", &ValidationError{Field: "upload_type"}
			}
			urlKey := "img_url"
			if op.file == "file" {
				urlKey = "file_url"
			}
			if len(fields[urlKey]) == 0 || scalar(fields[urlKey]) == "" {
				return nil, nil, "", &ValidationError{Field: urlKey}
			}
		} else {
			body, contentType, err := multipartBody(op.file, file, fields)
			return query, body, contentType, err
		}
	}
	raw, err = json.Marshal(fields)
	return query, bytes.NewReader(raw), "application/json", err
}

func scalar(raw json.RawMessage) string {
	if len(raw) > 0 && raw[0] == '"' {
		var s string
		json.Unmarshal(raw, &s)
		return s
	}
	return string(raw)
}

func multipartBody(key string, file *types.File, fields map[string]json.RawMessage) (io.Reader, string, error) {
	if file == nil || file.Reader == nil || file.Name == "" || strings.ContainsAny(file.Name, "\r\n") {
		return nil, "", &ValidationError{Field: key}
	}
	// Buffer only the framing and stream the file between the two boundaries.
	var framing bytes.Buffer
	w := multipart.NewWriter(&framing)
	for k, v := range fields {
		if strings.ContainsAny(k, "\r\n") {
			return nil, "", &ValidationError{Field: "form field"}
		}
		if err := w.WriteField(k, scalar(v)); err != nil {
			return nil, "", err
		}
	}
	if _, err := w.CreateFormFile(key, file.Name); err != nil {
		return nil, "", err
	}
	split := framing.Len()
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	body := io.MultiReader(bytes.NewReader(framing.Bytes()[:split]), file.Reader, bytes.NewReader(framing.Bytes()[split:]))
	return body, w.FormDataContentType(), nil
}
