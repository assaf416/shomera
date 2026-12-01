package messaging

import "testing"

// Verifies Load() finds config/messaging.json by walking up to the repo root
// and parses both sections. Does NOT send any email/SMS.
func TestLoadRealConfig(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.SMTP.Host == "" || c.SMTP.Port == 0 {
		t.Errorf("smtp host/port missing: %q:%d", c.SMTP.Host, c.SMTP.Port)
	}
	if c.SMTP.Username == "" || c.SMTP.Password == "" {
		t.Error("smtp credentials missing")
	}
	if c.SMS.Endpoint == "" || c.SMS.Token == "" || c.SMS.Username == "" {
		t.Error("sms credentials missing")
	}
	if c.SMS.MessageParam == "" {
		t.Error("sms message_param missing")
	}
	// log only non-secret fields
	t.Logf("smtp=%s:%d sms.provider=%s sms.sender=%s msgParam=%s",
		c.SMTP.Host, c.SMTP.Port, c.SMS.Provider, c.SMS.Sender, c.SMS.MessageParam)
}
