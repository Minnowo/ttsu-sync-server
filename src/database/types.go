package database

type TsuNodeData struct {
	ID     NodeID `json:"id"`
	Parent NodeID `json:"parentId"`
	Name   string `json:"name"`
	Path   string `json:"path"`
}

type TsuNodeTree struct {
	Node     TsuNodeData   `json:"node"`
	Children []TsuNodeTree `json:"children"`
}
