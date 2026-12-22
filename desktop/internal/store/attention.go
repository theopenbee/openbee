package store

import (
	"errors"
	"log"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
	"github.com/theopenbee/openbee/desktop/locales"
)

const confirmationID = "notifications-enabled"

var ErrNotificationsDenied = errors.New("notifications are not allowed")

func (s *Store) SetActive(conversationID string) {
	if s.active != conversationID {
		s.touch()
	}
	s.active = conversationID
	if s.o.Notifier.Foreground() {
		s.closeActive()
	}
}

func (s *Store) Active() string {
	return s.active
}

func (s *Store) SetDetached(conversationID string, open bool) {
	if s.detached[conversationID] != open {
		s.touch()
	}
	if open {
		if s.detached == nil {
			s.detached = map[string]bool{}
		}
		s.detached[conversationID] = true
		return
	}
	delete(s.detached, conversationID)
	if s.focused == conversationID {
		s.focused = ""
	}
}

func (s *Store) FocusDetached(conversationID string) {
	if !s.detached[conversationID] {
		conversationID = ""
	}
	if s.focused == conversationID {
		return
	}
	s.touch()
	s.focused = conversationID
	if !s.foreground || s.Phase != PhaseReady {
		return
	}
	s.closeActive()
	s.markReading()
}

func (s *Store) FocusedDetached() string {
	return s.focused
}

func (s *Store) reading() string {
	if s.focused != "" {
		return s.focused
	}
	return s.active
}

func (s *Store) shown(conversationID string) bool {
	return conversationID == s.active || s.detached[conversationID]
}

func (s *Store) markReading() {
	if ch, ok := s.chats[s.reading()]; ok && ch.Loaded {
		ch.MarkRead(0)
	}
}

func (s *Store) UnreadTotal() int {
	return model.UnreadTotal(s.summaries())
}

func (s *Store) closeActive() {
	if cid := s.reading(); cid != "" {
		s.o.Notifier.CloseConversation(cid)
	}
}

func (s *Store) syncUnread() {
	s.setUnread(s.UnreadTotal())
}

func (s *Store) setUnread(n int) {
	if n == s.unread {
		return
	}
	s.unread = n
	s.o.Notifier.SetUnread(n)
}

func (s *Store) attend(ev api.ChatEvent, unknownWorker bool) {
	if !s.wantsNotification(ev) {
		return
	}
	if unknownWorker || !s.Workers.Loaded {
		s.Workers.refetch(func() {
			if s.wantsNotification(ev) {
				s.notify(ev)
			}
		})
		return
	}
	s.notify(ev)
}

func (s *Store) wantsNotification(ev api.ChatEvent) bool {
	n := s.o.Notifier
	return s.Prefs.Notifications == prefs.NotificationsOn && n.Supported() && model.ShouldNotify(ev, n.Foreground())
}

func (s *Store) notify(ev api.ChatEvent) {
	s.show(s.notification(ev))
}

func (s *Store) show(n Notification) {
	s.o.Notifier.Show(n, s.notificationShown)
}

func (s *Store) notificationShown(err error) {
	switch {
	case errors.Is(err, ErrNotificationsDenied):
		s.setNotificationsDenied(true)
	case err != nil:
		log.Printf("store: show notification: %v", err)
	default:
		s.setNotificationsDenied(false)
	}
}

func (s *Store) NotificationsSupported() bool {
	return s.o.Notifier.Supported()
}

func (s *Store) SetNotifications(on bool) {
	s.touch()
	choice := prefs.NotificationsOff
	if on {
		choice = prefs.NotificationsOn
	}
	s.Prefs.Notifications = choice
	s.savePrefs()
	if on && s.NotificationsSupported() {
		s.show(Notification{ID: confirmationID, Title: locales.In(s.language()).NotificationsEnabledTitle()})
	}
}

func (s *Store) DismissNotificationsHint() {
	s.touch()
	s.Prefs.NotificationsHintDismissed = true
	s.savePrefs()
}

func (s *Store) setNotificationsDenied(denied bool) {
	if s.Prefs.NotificationsDenied == denied {
		return
	}
	s.Prefs.NotificationsDenied = denied
	s.savePrefs()
}

func (s *Store) notification(ev api.ChatEvent) Notification {
	msgs := locales.In(s.language())
	cid := ev.ConversationID
	m := *ev.Message
	workers := s.WorkerMap()
	title := msgs.ChatBeeLabel()
	if id, ok := api.ConversationWorkerID(cid); ok {
		title = msgs.ChatDeletedWorker()
		if w, found := workers[id]; found {
			title = w.Name
		}
	}
	last := &api.LastMessage{Sender: m.Sender, Kind: m.Kind, Preview: model.PreviewText(m.Content), MediaPaths: m.MediaPaths, TS: m.TS}
	if m.Handoff != nil {
		last.HandoffWorkerID = m.Handoff.WorkerID
	}
	body := previewBody(msgs, model.ConversationPreview(api.ConversationSummary{ID: cid, LastMessage: last}, workers))
	if body == "" {
		body = msgs.NotificationsNewMessage()
	}
	return Notification{ID: cid + "/" + m.ID, Group: cid, Title: title, Body: body, ConversationID: cid}
}

func previewBody(msgs locales.Messages, p model.Preview) string {
	switch p.Kind {
	case model.PreviewHandoff:
		name := p.WorkerName
		if p.WorkerDeleted {
			name = msgs.ChatDeletedWorker()
		}
		return msgs.ChatHandedOffTo(name)
	case model.PreviewYou:
		return msgs.ChatYouPrefix() + previewContent(msgs, p)
	}
	return previewContent(msgs, p)
}

func previewContent(msgs locales.Messages, p model.Preview) string {
	switch p.Media {
	case model.MediaImage:
		return msgs.ChatImagePreview()
	case model.MediaFile:
		return msgs.ChatFilePreview()
	}
	return p.Text
}
