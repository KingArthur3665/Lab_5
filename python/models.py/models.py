from datetime import datetime
from typing import List


class Product:
    """Класс для хранения информации о товаре."""

    def __init__(self, name: str, price: float, quantity: int):
        self.name = name
        self.price = price
        self.quantity = quantity


class Address:
    """Класс для хранения адреса пользователя."""

    def __init__(self, city: str, street: str, house: str):
        self.city = city
        self.street = street
        self.house = house


class User:
    """Класс для хранения информации о пользователе."""

    def __init__(
        self,
        name: str,
        age: int,
        address: Address,
        products: List[Product],
        registration_date: datetime
    ):
        self.name = name
        self.age = age
        self.address = address
        self.products = products
        self.registration_date = registration_date
