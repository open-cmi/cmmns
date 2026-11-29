package time

func SetTimeSetting(req *SettingRequest) error {
	return nil
}

func GetTimeSetting() *SettingRequest {
	return &SettingRequest{
		TimeZone: GetCurrentTimeZone(),
	}
}
