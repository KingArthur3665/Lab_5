
from init_subclass_work import ProductModel, UserModel, SerializableBase


def main():
    product = ProductModel("Монитор", 18000.0)
    user = UserModel("Артур", 21)

    print("Сериализация товара:")
    print(product.to_dict())

    print("\nСериализация пользователя:")
    print(user.to_dict())

    print("\nЗарегистрированные классы:")
    print(list(SerializableBase.registry.keys()))


if __name__ == "__main__":
    main()
