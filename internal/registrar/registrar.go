package registrar

import "gorm.io/gorm"

type Callback func(*gorm.DB)

type CallbackRegister interface {
	Register(name string, fn func(*gorm.DB)) error
}

type Registrar interface {
	Add(register CallbackRegister, name string, callback Callback)
	Register() error
}

type registrar struct {
	pluginName string
	items      []item
}

type item struct {
	name     string
	callback Callback
	register CallbackRegister
}

func New(pluginName string) Registrar {
	return &registrar{
		pluginName: pluginName,
	}
}

func (r *registrar) Add(register CallbackRegister, name string, callback Callback) {
	r.items = append(r.items, item{
		name:     name,
		callback: callback,
		register: register,
	})
}

func (r *registrar) Register() error {
	for _, cr := range r.items {
		err := cr.register.Register(r.pluginName+":"+cr.name, cr.callback)
		if err != nil {
			return err
		}
	}
	return nil
}
