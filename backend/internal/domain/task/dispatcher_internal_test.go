package task

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/theopenbee/openbee/internal/domain/delivery"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/platform"
)

func TestBuildInstruction_WithPlatformContext(t *testing.T) {
	platform.RegisterExtractor("testplatform", func(_ string) string {
		return `{"beta":{"open_id":"user_abc","chat_id":"chat_xyz"}}`
	})
	task := DispatchTask{
		TaskID:    "task-1",
		MessageID: "msg-1",
		ReplyTo: platform.InboundMessage{
			Platform: "testplatform",
			Raw:      "any-raw",
		},
		Instruction: "do something",
	}
	got := buildInstruction(task, nil)

	assert.Contains(t, got, `"platform_context"`)
	assert.Contains(t, got, `"user_abc"`)
	assert.Contains(t, got, "do something")
}

func TestBuildInstruction_NoPlatformContext(t *testing.T) {
	task := DispatchTask{
		TaskID:      "task-1",
		MessageID:   "msg-1",
		Instruction: "do something",
	}
	got := buildInstruction(task, nil)

	assert.NotContains(t, got, `"platform_context"`, "platform_context should be omitted when empty")
}

func TestBuildInstruction_ProactiveTaskUsesSessionKey(t *testing.T) {
	for _, taskType := range []string{model.TaskTypeScheduled, model.TaskTypeCountdown} {
		t.Run(taskType, func(t *testing.T) {
			got := buildInstruction(DispatchTask{
				TaskID:      "task-1",
				MessageID:   "msg-1",
				SessionKey:  "beta:chat_1:user_1",
				TaskType:    taskType,
				Instruction: "report",
			}, nil)
			assert.Contains(t, got, `<task_meta>{"session_key":"beta:chat_1:user_1","task_id":"task-1","platform":"beta"}</task_meta>`)
			assert.NotContains(t, got, "msg-1")
		})
	}
}

func TestBuildInstruction_ImmediateTaskUsesMessageID(t *testing.T) {
	got := buildInstruction(DispatchTask{
		TaskID:      "task-1",
		MessageID:   "msg-1",
		SessionKey:  "beta:chat_1:user_1",
		TaskType:    model.TaskTypeImmediate,
		Instruction: "report",
	}, nil)
	assert.Contains(t, got, `<task_meta>{"message_id":"msg-1","task_id":"task-1","platform":"beta"}</task_meta>`)
	assert.NotContains(t, got, "session_key")
}

func TestBuildInstruction_LocalChatPlatform(t *testing.T) {
	got := buildInstruction(DispatchTask{
		TaskID:      "task-1",
		MessageID:   "msg-1",
		SessionKey:  "local:u1:worker:w1",
		TaskType:    model.TaskTypeImmediate,
		Instruction: "report",
	}, nil)
	assert.Contains(t, got, `"platform":"local"`)
}

func TestBuildInstruction_UIBlocksFollowTheChat(t *testing.T) {
	showsUI := func(id string) bool { return id == "lark" }
	got := buildInstruction(DispatchTask{
		TaskID:      "task-1",
		MessageID:   "msg-1",
		SessionKey:  "lark:c1:u1",
		TaskType:    model.TaskTypeImmediate,
		Instruction: "report",
	}, showsUI)
	assert.Contains(t, got, `<task_meta>{"message_id":"msg-1","task_id":"task-1","platform":"lark","ui_blocks":true}</task_meta>`)

	got = buildInstruction(DispatchTask{
		TaskID:      "task-1",
		MessageID:   "msg-1",
		SessionKey:  "telegram:c1:u1",
		TaskType:    model.TaskTypeImmediate,
		Instruction: "report",
	}, showsUI)
	assert.NotContains(t, got, "ui_blocks")
}

func TestDispatchTask_DeliveryTarget(t *testing.T) {
	cases := []struct {
		name string
		task DispatchTask
		want delivery.Target
	}{
		{"Immediate", DispatchTask{MessageID: "m", SessionKey: "s", TaskType: model.TaskTypeImmediate}, delivery.Target{MessageID: "m"}},
		{"Scheduled", DispatchTask{MessageID: "m", SessionKey: "s", TaskType: model.TaskTypeScheduled}, delivery.Target{SessionKey: "s"}},
		{"Countdown", DispatchTask{MessageID: "m", SessionKey: "s", TaskType: model.TaskTypeCountdown}, delivery.Target{SessionKey: "s"}},
		{"ScheduledWithoutSession", DispatchTask{MessageID: "m", TaskType: model.TaskTypeScheduled}, delivery.Target{MessageID: "m"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.task.DeliveryTarget())
		})
	}
}
