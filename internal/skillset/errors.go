package skillset

import "errors"

var (
	ErrReservedSkill = errors.New("skill is one of joe's own")
	ErrReservedName  = errors.New("skill name is reserved")
)
