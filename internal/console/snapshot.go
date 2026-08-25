package console

type auditSnapshot struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (c *Controller) SaveAudit() error {
	records := c.audit.List()
	snapshots := make([]auditSnapshot, 0, len(records))
	for _, r := range records {
		snapshots = append(snapshots, auditSnapshot{
			Kind:    r.Kind,
			Subject: r.Subject,
			Message: r.Message,
		})
	}
	return c.store.Save("audit.json", snapshots)
}

func (c *Controller) LoadAudit() error {
	if !c.store.Exists("audit.json") {
		return nil
	}
	var snapshots []auditSnapshot
	if err := c.store.Load("audit.json", &snapshots); err != nil {
		return err
	}
	for _, s := range snapshots {
		c.audit.Mark(s.Kind, s.Subject, s.Message)
	}
	return nil
}
