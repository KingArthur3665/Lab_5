import unittest
from datetime import datetime

from models_work import Product, Address, User
from serializer_work import to_dict, from_dict
from validator_work import validate, ValidationError
from metaclass_work import ProductModel, UserModel
from init_subclass_work import (
    ProductModel as ProductModelSubclass,
    UserModel as UserModelSubclass,
)


class TestLab5(unittest.TestCase):

    def setUp(self):
        product = Product("Настольный ПК", 75000.0, 2)
        address = Address("Ставрополь", "Кулакова", "2")

        self.user = User(
            "Артур",
            21,
            address,
            [product],
            datetime(2026, 12, 12, 12, 12)
        )

    def test_serialization(self):
        data = to_dict(self.user)
        self.assertEqual(data["name"], "Артур")

    def test_deserialization(self):
        data = to_dict(self.user)
        restored = from_dict(User, data)
        self.assertEqual(restored.name, "Артур")
        self.assertEqual(restored.address.city, "Ставрополь")

    def test_validation(self):
        self.assertTrue(validate(self.user))

    def test_invalid_validation(self):
        self.user.age = "двадцать один"
        with self.assertRaises(ValidationError):
            validate(self.user)

    def test_metaclass(self):
        product = ProductModel("Настольный ПК", 75000.0)
        self.assertEqual(product.to_dict()["name"], "Настольный ПК")

    def test_init_subclass(self):
        user = UserModelSubclass("Артур", 21)
        self.assertEqual(user.to_dict()["name"], "Артур")

    def test_subclass_product(self):
        product = ProductModelSubclass("Настольный ПК", 75000.0)
        self.assertEqual(product.to_dict()["price"], 75000.0)


if __name__ == "__main__":
    unittest.main()