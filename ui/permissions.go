package ui

type perm struct {
	name, desc string
	bit        uint
}

type permGroup struct {
	title string
	list  []perm
}

var permGroups = []permGroup{
	{"General Server Permissions", []perm{
		{"View Channels", "Allows members to view channels by default (excluding private channels).", 10},
		{"Manage Channels", "Allows members to create, edit, or delete channels.", 4},
		{"Manage Roles", "Allows members to create new roles and edit or delete roles lower than their highest role. Also allows members to change permissions of individual channels that they have access to.", 28},
		{"Create Expressions", "Allows members to add custom emoji, stickers, and sounds in this server.", 43},
		{"Manage Expressions", "Allows members to edit or remove custom emoji, stickers, and sounds in this server.", 30},
		{"View Audit Log", "Allows members to view a record of who made which changes in this server.", 7},
		{"View Server Insights", "Allows members to view Server Insights, which shows data on community growth, engagement, and more. This will allow them to see certain data about channel activity, even for channels they cannot access.", 19},
		{"Manage Webhooks", "Allows members to create, edit, or delete webhooks, which can post messages from other apps or sites into this server.", 29},
		{"Manage Server", "Allow members to change this server's name, switch regions, view all invites, add apps to this server and create and update AutoMod rules.", 5},
	}},
	{"Membership Permissions", []perm{
		{"Create Invite", "Allows members to invite new people to this server.", 0},
		{"Change Nickname", "Allows members to change their own nickname, a custom name for just this server.", 26},
		{"Manage Nicknames", "Allows members to change the nicknames of other members.", 27},
		{"Kick, Approve, and Reject Members", "Kick will remove other members from this server. Kicked members will be able to rejoin if they have another invite. If the server enables Member Requirements, this permission enables the ability to approve or reject members who request to join.", 1},
		{"Ban Members", "Allows members to permanently ban and delete the message history of other members from this server.", 2},
		{"Timeout Members", "When you put a user in timeout they will not be able to send messages in chat, reply within threads, react to messages, or speak in voice or Stage channels.", 40},
	}},
	{"Text Channel Permissions", []perm{
		{"Send Messages and Create Posts", "Allow members to send messages in text channels and create posts in forum channels.", 11},
		{"Send Messages in Threads and Posts", "Allow members to send messages in threads and in posts on forum channels.", 38},
		{"Create Public Threads", "Allow members to create threads that everyone in a channel can view.", 35},
		{"Create Private Threads", "Allow members to create invite-only threads.", 36},
		{"Embed Links", "Allows links that members share to show embedded content in text channels.", 14},
		{"Attach Files", "Allows members to upload files or media in text channels.", 15},
		{"Add Reactions", "Allows members to add new emoji reactions to a message. If this permission is disabled, members can still react using any existing reactions on a message.", 6},
		{"Use External Emoji", "Allows members to use emoji from other servers, if they're a Discord Nitro member.", 18},
		{"Use External Stickers", "Allows members to use stickers from other servers, if they're a Discord Nitro member.", 37},
		{"Mention @everyone, @here, and All Roles", "Allows members to use @everyone (everyone in the server) or @here (only online members in that channel). They can also @mention all roles, even if the role's “Allow anyone to mention this role” permission is disabled.", 17},
		{"Manage Messages", "Allows members to delete or remove embeds from messages by other members.", 13},
		{"Pin Messages", "Allows members to pin or unpin any message.", 51},
		{"Bypass Slowmode", "Allows members to send messages without being affected by slowmode.", 52},
		{"Manage Threads and Posts", "Allows members to rename, delete, close, and turn on slow mode for threads and posts. They can also view private threads.", 34},
		{"Read Message History", "Allows members to read previous messages sent in channels. If this permission is disabled, members only see messages sent when they are online. This does not fully apply to threads and forum posts.", 16},
		{"Send Text-to-Speech Messages", "Allows members to send text-to-speech messages by starting a message with /tts. These messages can be heard by anyone focused on the channel.", 12},
		{"Send Voice Messages", "Allows members to send voice messages.", 46},
		{"Create Polls", "Allows members to create polls.", 49},
	}},
	{"Voice Channel Permissions", []perm{
		{"Connect", "Allows members to join voice channels and hear others.", 20},
		{"Speak", "Allows members to talk in voice channels. If this permission is disabled, members are default muted until somebody with the “Mute Members” permission un-mutes them.", 21},
		{"Video", "Allows members to share their video, screen share, or stream a game in this server.", 9},
		{"Use Soundboard", "Allows members to send sounds from server soundboard.", 42},
		{"Use External Sounds", "Allows members to use sounds from other servers, if they're a Discord Nitro member.", 45},
		{"Use Voice Activity", "Allows members to speak in voice channels by simply talking. If this permission is disabled, members are required to use Push-to-talk. Good for controlling background noise or noisy members.", 25},
		{"Priority Speaker", "Allows members to be more easily heard in voice channels. When activated, the volume of others without this permission will be automatically lowered. Priority Speaker is activated by using the Push to Talk (Priority) keybind.", 8},
		{"Mute Members", "Allows members to mute other members in voice channels for everyone.", 22},
		{"Deafen Members", "Allows members to deafen other members in voice channels, which means they won't be able to speak or hear others.", 23},
		{"Move Members", "Allows members to disconnect or move other members between voice channels that the member with this permission has access to.", 24},
		{"Set Voice Channel Status", "Allows members to create and edit voice channel status.", 48},
	}},
	{"Apps Permissions", []perm{
		{"Use Application Commands", "Allows members to use commands from applications, including slash commands and context menu commands.", 31},
		{"Use Activities", "Allows members to use Activities.", 39},
		{"Use External Apps", "Allows apps that members have added to their account to post messages. When disabled, the messages will be private.", 50},
	}},
	{"Stage Channel Permissions", []perm{
		{"Request to Speak", "Allow requests to speak in Stage channels. Stage moderators manually approve or deny each request.", 32},
	}},
	{"Events Permissions", []perm{
		{"Create Events", "Allows members to create events.", 44},
		{"Manage Events", "Allows members to edit and cancel events.", 33},
	}},
	{"Advanced Permissions", []perm{
		{"Administrator", "Members with this permission will have every permission and will also bypass all channel specific permissions or restrictions (for example, these members would get access to all private channels). This is a dangerous permission to grant.", 3},
	}},
}
