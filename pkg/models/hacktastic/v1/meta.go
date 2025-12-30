package hacktastic_v1

import "time"

type HacktasticMetaEntry struct {
	ProcessTimeStart time.Time `json:"process_time_start"`
	ProcessTimeEnd   time.Time `json:"process_time_end"`
	ToolName         string    `json:"name"`
}

func (metaEntry *HacktasticMetaEntry) ProcessDuration() time.Duration {
	return metaEntry.ProcessTimeEnd.Sub(metaEntry.ProcessTimeStart)
}

type HacktasticMeta struct {
	Previous []HacktasticMetaEntry `json:"previous"`
	HacktasticMetaEntry
}
