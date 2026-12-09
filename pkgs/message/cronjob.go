package message

import "github.com/google/uuid"

const CronJobTrigger MessageType = "CronJobTrigger"

type CronJobTriggerMessage struct {
	ID       string      `json:"id"`
	InvokeID string      `json:"invoke_id"`
	Type     MessageType `json:"type"`
	Prompt   string      `json:"prompt"`
}

func (c *CronJobTriggerMessage) GetID() string {
	return c.ID
}

func (c *CronJobTriggerMessage) GetInvokeID() string {
	return c.InvokeID
}

func (c *CronJobTriggerMessage) GetType() MessageType {
	return c.Type
}

func (c *CronJobTriggerMessage) SetInvokeID(id string) {
	c.InvokeID = id
}

func NewCronJobTriggerMessage(prompt string) *CronJobTriggerMessage {
	return &CronJobTriggerMessage{
		ID:       uuid.New().String(),
		InvokeID: "",
		Type:     CronJobTrigger,
		Prompt:   prompt,
	}
}
