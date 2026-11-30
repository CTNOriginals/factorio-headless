package cli

// TList is a list of commands, in the order of the help.
type TList []*Definition

func (this TList) GetDefinitionByName(name string) *Definition {
	for _, definition := range this {
		if definition.Name == name {
			return definition
		}
	}

	return nil
}

// nodes returns the commands that are not hidden as trees for the help.
func (this TList) nodes(recurse bool) []STreeNode {
	var nodes []STreeNode
	for _, definition := range this {
		if !definition.Hidden {
			nodes = append(nodes, definition.node(recurse))
		}
	}

	return nodes
}
