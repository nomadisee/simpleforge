package cmdrepo

type AttributeValueDb interface {
}

type AttributeValueRepo struct {
	attributeValueDb AttributeValueDb
}

func NewAttributeValueRepo(attributeValueDb AttributeValueDb) AttributeValueRepo {
	return AttributeValueRepo{
		attributeValueDb: attributeValueDb,
	}
}
