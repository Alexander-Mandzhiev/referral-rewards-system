package model

type UserStatus struct {
	User           *User
	Tasks          []*UserTaskWithDetails
	Transactions   []*Transaction
	SocialLinks    []*UserSocialLink
	Referrer       *User
	TotalEarned    int
	TotalReferrals int
}

type UserTaskWithDetails struct {
	UserTask *UserTask
	Task     *Task
}
