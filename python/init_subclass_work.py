
from serializer_work import to_dict


class SerializableBase:
    registry = {}

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)

        def to_dict_method(self):
            return to_dict(self)

        cls.to_dict = to_dict_method
        SerializableBase.registry[cls.__name__] = cls


class ProductModel(SerializableBase):
    def __init__(self, name, price):
        self.name = name
        self.price = price


class UserModel(SerializableBase):
    def __init__(self, name, age):
        self.name = name
        self.age = age
