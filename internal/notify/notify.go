// Package notify shows desktop notifications.
package notify

// Send shows a notification with a title and a body.
func Send(title, body string) error {
	return send(title, body)
}
