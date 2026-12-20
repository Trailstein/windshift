package models

// PublicBoardCard contains the fields a published board can display.
type PublicBoardCard struct {
	Key            string             `json:"key"`
	Title          string             `json:"title"`
	PriorityName   string             `json:"priority_name,omitempty"`
	PriorityIcon   string             `json:"priority_icon,omitempty"`
	PriorityColor  string             `json:"priority_color,omitempty"`
	AssigneeName   string             `json:"assignee_name,omitempty"`
	AssigneeAvatar string             `json:"assignee_avatar,omitempty"`
	Labels         []PublicBoardLabel `json:"labels,omitempty"`
	MilestoneIDs   []int              `json:"milestone_ids,omitempty"`
	DueDate        string             `json:"due_date,omitempty"`
	StatusName     string             `json:"status_name,omitempty"`
	ItemTypeName   string             `json:"item_type_name,omitempty"`
	StoryPoints    *float64           `json:"story_points,omitempty"`
}

type PublicBoardMilestone struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	TargetDate    string `json:"target_date,omitempty"`
	Status        string `json:"status,omitempty"`
	CategoryColor string `json:"category_color,omitempty"`
}

type PublicBoardLabel struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type PublicBoardColumn struct {
	Name     string            `json:"name"`
	Color    string            `json:"color"`
	WIPLimit *int              `json:"wip_limit,omitempty"`
	Items    []PublicBoardCard `json:"items"`
}

type PublicBoardResponse struct {
	Collection struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"collection"`
	Columns     []PublicBoardColumn    `json:"columns"`
	CardFields  []ListColumn           `json:"card_fields,omitempty"`
	Swimlanes   bool                   `json:"swimlanes"`
	Milestones  []PublicBoardMilestone `json:"milestones,omitempty"`
	TotalItems  int                    `json:"total_items"`
	LoadedItems int                    `json:"loaded_items"`
	Truncated   bool                   `json:"truncated"`
	ItemLimit   int                    `json:"item_limit"`
	UpdatedAt   string                 `json:"updated_at"`
}

type PublicBoardComment struct {
	AuthorName   string `json:"author_name"`
	AuthorAvatar string `json:"author_avatar,omitempty"`
	Content      string `json:"content"`
	ContentHTML  string `json:"content_html,omitempty"`
	CreatedAt    string `json:"created_at"`
}

type PublicBoardItemResponse struct {
	Key             string               `json:"key"`
	Title           string               `json:"title"`
	Description     string               `json:"description"`
	DescriptionHTML string               `json:"description_html,omitempty"`
	StatusName      string               `json:"status_name,omitempty"`
	StatusColor     string               `json:"status_color,omitempty"`
	PriorityName    string               `json:"priority_name,omitempty"`
	PriorityIcon    string               `json:"priority_icon,omitempty"`
	PriorityColor   string               `json:"priority_color,omitempty"`
	ItemTypeName    string               `json:"item_type_name,omitempty"`
	ItemTypeIcon    string               `json:"item_type_icon,omitempty"`
	ItemTypeColor   string               `json:"item_type_color,omitempty"`
	AssigneeName    string               `json:"assignee_name,omitempty"`
	AssigneeAvatar  string               `json:"assignee_avatar,omitempty"`
	DueDate         string               `json:"due_date,omitempty"`
	Labels          []PublicBoardLabel   `json:"labels,omitempty"`
	StoryPoints     *float64             `json:"story_points,omitempty"`
	Comments        []PublicBoardComment `json:"comments"`
	CreatedAt       string               `json:"created_at"`
}
