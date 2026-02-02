package styles

type Command struct {
	Name    string
	Aliases []string
	Icon    string
}

type ListItem struct {
	Icon  string
	Label string
}

var AvailableCommands = []Command{
	{Name: CmdInstall, Aliases: []string{"i", "in"}, Icon: InstallIcon},
	{Name: CmdUse, Aliases: []string{"u", "switch"}, Icon: UseIcon},
	{Name: CmdRemove, Aliases: []string{"r", "rm"}, Icon: RemoveIcon},
	{Name: CmdList, Aliases: []string{"ls"}, Icon: ListIcon},
	{Name: CmdHelp, Aliases: []string{"h", "?"}, Icon: HelpIcon},
}
