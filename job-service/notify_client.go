package main

import (
	"fmt"

	"github.com/go-resty/resty/v2"
)

func NotifyNewJob(title string, salary float64, company string) error {
	client := resty.New()

	client.OnBeforeRequest(func(c *resty.Client, req *resty.Request) error {
		fmt.Println("[Resty] Sending notification:", req.Method, req.URL)
		return nil
	})

	client.OnAfterResponse(func(c *resty.Client, resp *resty.Response) error {
		fmt.Println("[Resty] Notification response:", resp.StatusCode(), resp.String())
		return nil
	})

	resp, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(map[string]interface{}{
			"title":   title,
			"salary":  salary,
			"company": company,
		}).
		Post("http://localhost:8082/notify")

	if err != nil {
		return fmt.Errorf("failed to notify: %v", err)
	}

	if resp.StatusCode() != 200 {
		return fmt.Errorf("notify-service returned: %d", resp.StatusCode())
	}

	return nil
}
