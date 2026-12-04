package rabbitmq

import (
	"buma/internal/image"
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/rabbitmq/rabbitmq-amqp-go-client/pkg/rabbitmqamqp"
)

type consumer struct {
	env     *rabbitmqamqp.Environment
	conn    *rabbitmqamqp.Consumer
	service *image.ImageService
}

func NewConsumer(ctx context.Context, rabbitUrl string, s *image.ImageService) (*consumer, error) {
	env := rabbitmqamqp.NewEnvironment(rabbitUrl, &rabbitmqamqp.AmqpConnOptions{})

	conn, err := env.NewConnection(ctx)
	if err != nil {
		return nil, err
	}

	_, err = conn.Management().DeclareExchange(ctx, &rabbitmqamqp.DirectExchangeSpecification{Name: "s3"})
	if err != nil {
		return nil, err
	}

	_, err = conn.Management().DeclareQueue(ctx, &rabbitmqamqp.QuorumQueueSpecification{Name: "events"})
	if err != nil {
		return nil, err
	}

	_, err = conn.Management().Bind(ctx, &rabbitmqamqp.ExchangeToQueueBindingSpecification{
		SourceExchange:   "s3",
		DestinationQueue: "events",
		BindingKey:       "s3",
	})
	if err != nil {
		return nil, err
	}

	c, err := conn.NewConsumer(ctx, "events", nil)
	if err != nil {
		return nil, err
	}

	return &consumer{env: env, conn: c, service: s}, nil
}

func (c *consumer) Close(ctx context.Context) error {
	err := c.env.CloseConnections(ctx)
	if err != nil {
		return err
	}

	err = c.conn.Close(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (c *consumer) Start(ctx context.Context) error {
	for {
		r, err := c.conn.Receive(ctx)
		if err != nil {
			log.Println(err)
			continue
		}

		var event struct {
			EventName string `json:"EventName"`
			Key       string `json:"Key"`
			Records   []struct {
				RequestParameters struct {
					ContentType string `json:"content-type"`
				}
			}
		}

		err = json.Unmarshal(r.Message().GetData(), &event)
		if err != nil {
			log.Println(err)
			continue
		}

		if event.EventName == "s3:ObjectCreated:Put" {
			err = c.service.UpdateImage(ctx, strings.TrimPrefix(event.Key, "images/"), event.Records[0].RequestParameters.ContentType)
			if err != nil {
				log.Println(err)
				continue
			}
		}

		err = r.Accept(ctx)
		if err != nil {
			log.Println(err)
		}
	}
}
