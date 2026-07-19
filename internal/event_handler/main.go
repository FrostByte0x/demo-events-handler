package eventhandler

import "log/slog"

func HandleEvent(payload []byte) error {
	slog.Info("I got a payload!", "length", len(payload))
	slog.Debug("Message", "value", string(payload))
	return nil
}
