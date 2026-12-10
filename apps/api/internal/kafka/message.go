package kafka

import (
	"fmt"
	"time"

	kafkago "github.com/segmentio/kafka-go"

	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/service"
)

const (
	headerFilename       = "filename"
	headerLocation       = "location"
	headerJobDescription = "job_description"
	headerUploadedAt     = "uploaded_at"
	headerContentType    = "content_type"
	contentTypePDF       = "application/pdf"
	maxMessageBytes      = 10 << 20
)

func encodeMessage(event service.ResumeUploadedEvent) kafkago.Message {
	headers := []kafkago.Header{
		{Key: headerFilename, Value: []byte(event.Filename)},
		{Key: headerUploadedAt, Value: []byte(event.UploadedAt.UTC().Format(time.RFC3339Nano))},
		{Key: headerContentType, Value: []byte(contentTypePDF)},
	}
	if event.Location != "" {
		headers = append(headers, kafkago.Header{Key: headerLocation, Value: []byte(event.Location)})
	}
	if event.JobDescription != "" {
		headers = append(headers, kafkago.Header{Key: headerJobDescription, Value: []byte(event.JobDescription)})
	}

	return kafkago.Message{
		Key:     []byte(event.Filename),
		Value:   event.Content,
		Time:    event.UploadedAt,
		Headers: headers,
	}
}

func decodeMessage(msg kafkago.Message) (service.ResumeUploadedEvent, error) {
	var event service.ResumeUploadedEvent
	var uploadedAt string

	for _, header := range msg.Headers {
		switch header.Key {
		case headerFilename:
			event.Filename = string(header.Value)
		case headerLocation:
			event.Location = string(header.Value)
		case headerJobDescription:
			event.JobDescription = string(header.Value)
		case headerUploadedAt:
			uploadedAt = string(header.Value)
		case headerContentType:
			if string(header.Value) != contentTypePDF {
				return event, fmt.Errorf("unsupported content type %q", header.Value)
			}
		}
	}

	if event.Filename == "" {
		return event, fmt.Errorf("missing %q header", headerFilename)
	}
	if len(msg.Value) == 0 {
		return event, fmt.Errorf("empty pdf payload")
	}
	if uploadedAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, uploadedAt)
		if err != nil {
			return event, fmt.Errorf("parse %q header: %w", headerUploadedAt, err)
		}
		event.UploadedAt = parsed
	}

	event.Content = msg.Value
	return event, nil
}
