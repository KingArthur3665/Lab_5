
from metaclass_work import ProductModel, UserModel, SerializableMeta


def main():
    product = ProductModel("Настольный ПК", 75000.0)
    user = UserModel("Артур", 21)

    print("Сериализация товара:")
    print(product.to_dict())

    print("\nСериализация пользователя:")
    print(user.to_dict())

    print("\nЗарегистрированные классы:")
    print(list(SerializableMeta.registry.keys()))


if __name__ == "__main__":
    main()
