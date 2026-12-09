package message_test

import (
	"testing"

	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
)

func TestNewCronJobTriggerMessage(t *testing.T) {
	m := message.NewCronJobTriggerMessage("run the report")

	assert.NotEmpty(t, m.GetID())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, message.CronJobTrigger, m.GetType())
	assert.Equal(t, "run the report", m.Prompt)
}

func TestCronJobTriggerMessage_SetInvokeID(t *testing.T) {
	m := message.NewCronJobTriggerMessage("run")
	m.SetInvokeID("invoke-1")

	assert.Equal(t, "invoke-1", m.GetInvokeID())
}
