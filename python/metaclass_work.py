
from serializer_work import to_dict


class SerializableMeta(type):
    """Метакласс для автоматического добавления сериализации."""

    registry = {}

    def __new__(mcs, name, bases, namespace):
        cls = super().__new__(mcs, name, bases, namespace)

        if name != "SerializableBase":
            def to_dict_method(self):
                return to_dict(self)

            cls.to_dict = to_dict_method
            mcs.registry[name] = cls

        return cls


class SerializableBase(metaclass=SerializableMeta):
    pass


class ProductModel(SerializableBase):
    def __init__(self, name, price):
        self.name = name
        self.price = price


class UserModel(SerializableBase):
    def __init__(self, name, age):
        self.name = name
        self.age = age
