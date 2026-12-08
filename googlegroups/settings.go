package googlegroups

type Role int

const (
	Owners       Role = 1
	Managers     Role = 2
	Members      Role = 3
	Organization Role = 4
	Anyone       Role = 5
	// NoRole is set by Google on some groups, such as member management on synced groups.
	NoRole Role = 6
)

type Join int

const (
	AnyoneCanAsk                    Join = 1
	AnyoneCanJoin                   Join = 2
	InvitedOnly                     Join = 3
	OrganizationCanAsk              Join = 4
	OrganizationCanJoin             Join = 5
	OrganizationCanJoinAnyoneCanAsk Join = 6
)

type Type int

const (
	Discussion         Type = 1
	QA                 Type = 2
	CollaborativeInbox Type = 3
)

type Moderation int

const (
	NoModeration        Moderation = 1
	ModerateNonMembers  Moderation = 2
	ModerateAllMessages Moderation = 3
)

type NewMembers int

const (
	NewMembersCannotPost NewMembers = 1
	NewMembersCanPost    NewMembers = 2
	NewMembersModerated  NewMembers = 3
)

type Sender int

const (
	AuthorAddress Sender = 0
	GroupAddress  Sender = 1
)

type ReplyTo int

const (
	ReplyToUserChoice ReplyTo = 1
	ReplyToAuthor     ReplyTo = 2
	ReplyToOwners     ReplyTo = 3
	ReplyToGroup      ReplyTo = 4
	ReplyToManagers   ReplyTo = 5
	ReplyToCustom     ReplyTo = 6
)

type Spam int

const (
	ModerateAndNotify Spam = 1
	ModerateQuietly   Spam = 2
	AllowSpam         Spam = 3
	RejectSpam        Spam = 4
)

type Settings struct {
	Address string

	Name        string
	Description string
	Type        Type

	WhoCanSeeGroup           Role
	WhoCanJoin               Join
	WhoCanViewConversations  Role
	WhoCanPost               Role
	WhoCanViewMembers        Role
	WhoCanManageMembers      Role
	WhoCanModifyCustomRoles  Role
	WhoCanModifyGroupDetails Role
	WhoCanContactOwners      Role
	WhoCanViewMemberEmails   Role
	WhoCanReplyPrivately     Role
	WhoCanAttachFiles        Role
	WhoCanModerateContent    Role
	WhoCanModerateMetadata   Role
	WhoCanPostAsGroup        Role

	MessageModeration Moderation
	NewMembers        NewMembers
	ExternalMembers   bool

	AllowEmailPosting   bool
	AllowWebPosting     bool
	ConversationHistory bool
	ConversationMode    bool

	DefaultSender Sender
	SubjectPrefix string
	ReplyTo       ReplyTo
	CustomReplyTo string
	SpamHandling  Spam

	raw  any
	read *Settings
}

type kind int

const (
	plain kind = iota
	// Role in field 1, roles checked in field 3.
	permission
	// 1 for true, 2 for false.
	oneOrTwo
)

// Paths from the root of the Ryxkbe response.

func info(fields ...int) []int { return append([]int{2}, fields...) }
func perm(fields ...int) []int { return append([]int{3, 32}, fields...) }
func gen(fields ...int) []int  { return append([]int{3, 33}, fields...) }

type setting struct {
	name string
	path []int
	kind kind
	ptr  func(*Settings) any
}

func layout() []setting {
	return []setting{
		{"Name", info(1), plain, func(s *Settings) any { return &s.Name }},
		{"Description", info(2), plain, func(s *Settings) any { return &s.Description }},
		{"Type", info(9), plain, func(s *Settings) any { return &s.Type }},

		{"WhoCanViewConversations", perm(1), permission, func(s *Settings) any { return &s.WhoCanViewConversations }},
		{"WhoCanPost", perm(2, 1), permission, func(s *Settings) any { return &s.WhoCanPost }},
		{"MessageModeration", perm(2, 2), plain, func(s *Settings) any { return &s.MessageModeration }},
		{"NewMembers", perm(2, 3), plain, func(s *Settings) any { return &s.NewMembers }},
		{"WhoCanPostAsGroup", perm(3), permission, func(s *Settings) any { return &s.WhoCanPostAsGroup }},
		{"WhoCanAttachFiles", perm(4), permission, func(s *Settings) any { return &s.WhoCanAttachFiles }},
		{"WhoCanReplyPrivately", perm(5), permission, func(s *Settings) any { return &s.WhoCanReplyPrivately }},
		{"WhoCanModifyCustomRoles", perm(7), permission, func(s *Settings) any { return &s.WhoCanModifyCustomRoles }},
		{"WhoCanViewMembers", perm(8), permission, func(s *Settings) any { return &s.WhoCanViewMembers }},
		{"WhoCanViewMemberEmails", perm(9), permission, func(s *Settings) any { return &s.WhoCanViewMemberEmails }},
		{"WhoCanContactOwners", perm(10), permission, func(s *Settings) any { return &s.WhoCanContactOwners }},
		{"WhoCanManageMembers", perm(11), permission, func(s *Settings) any { return &s.WhoCanManageMembers }},
		{"WhoCanModerateContent", perm(12), permission, func(s *Settings) any { return &s.WhoCanModerateContent }},
		{"WhoCanModerateMetadata", perm(13), permission, func(s *Settings) any { return &s.WhoCanModerateMetadata }},
		{"WhoCanJoin", perm(14, 1), plain, func(s *Settings) any { return &s.WhoCanJoin }},
		{"WhoCanModifyGroupDetails", perm(15), permission, func(s *Settings) any { return &s.WhoCanModifyGroupDetails }},
		{"WhoCanSeeGroup", perm(16), permission, func(s *Settings) any { return &s.WhoCanSeeGroup }},

		{"AllowEmailPosting", gen(1, 9), plain, func(s *Settings) any { return &s.AllowEmailPosting }},
		{"AllowWebPosting", gen(1, 10), plain, func(s *Settings) any { return &s.AllowWebPosting }},
		{"SubjectPrefix", gen(3, 1), plain, func(s *Settings) any { return &s.SubjectPrefix }},
		{"ConversationHistory", gen(3, 3), plain, func(s *Settings) any { return &s.ConversationHistory }},
		{"DefaultSender", gen(3, 4), plain, func(s *Settings) any { return &s.DefaultSender }},
		{"ConversationMode", gen(3, 5), plain, func(s *Settings) any { return &s.ConversationMode }},
		{"SpamHandling", gen(3, 7), plain, func(s *Settings) any { return &s.SpamHandling }},
		{"ReplyTo", gen(3, 8), plain, func(s *Settings) any { return &s.ReplyTo }},
		{"CustomReplyTo", gen(3, 9), plain, func(s *Settings) any { return &s.CustomReplyTo }},
		{"ExternalMembers", gen(5, 1), oneOrTwo, func(s *Settings) any { return &s.ExternalMembers }},
	}
}
