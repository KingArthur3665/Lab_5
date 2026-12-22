
from datetime import datetime

from models_work import Product, Address, User
from serializer_work import to_dict, from_dict
from validator_work import validate, ValidationError


def main():
    product = Product("Настольный ПК", 75000.0, 2)
    address = Address("Ставрополь", "Кулакова", "2")

    user = User(
        "Артур",
        21,
        address,
        [product],
        datetime(2026, 12, 12, 12, 12)
    )

    data = to_dict(user)

    print("Сериализация:")
    print(data)

    restored_user = from_dict(User, data)

    print("\nДесериализация:")
    print(restored_user.name)
    print(restored_user.address.city)
    print(restored_user.products[0].name)
    print(restored_user.registration_date)

    print("\nПроверка типов:")

    try:
        validate(restored_user)
        print("Данные пользователя корректны")
    except ValidationError as error:
        print("Ошибка:", error)


if __name__ == "__main__":
    main()
