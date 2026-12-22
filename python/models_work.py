from datetime import datetime
from typing import List


class Product:
    name: str
    price: float
    quantity: int

    def __init__(self, name: str, price: float, quantity: int):
        self.name = name
        self.price = price
        self.quantity = quantity


class Address:
    city: str
    street: str
    house: str

    def __init__(self, city: str, street: str, house: str):
        self.city = city
        self.street = street
        self.house = house


class User:
    name: str
    age: int
    address: Address
    products: List[Product]
    registration_date: datetime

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