
from typing import get_type_hints, get_origin, get_args, Union


class ValidationError(Exception):
    """Ошибка проверки данных."""


def validate(obj):
    """Проверяет соответствие полей объекта указанным типам."""

    hints = get_type_hints(type(obj))

    for name, expected_type in hints.items():
        value = getattr(obj, name)
        origin = get_origin(expected_type)
        args = get_args(expected_type)

        if origin is list:
            if not isinstance(value, list):
                raise ValidationError(
                    f"Поле {name} должно быть списком"
                )

            item_type = args[0]
            for item in value:
                if not isinstance(item, item_type):
                    raise ValidationError(
                        f"Неверный тип элемента в поле {name}"
                    )

        elif origin is Union:
            if not isinstance(value, args):
                raise ValidationError(
                    f"Неверный тип поля {name}"
                )

        elif not isinstance(value, expected_type):
            raise ValidationError(
                f"Поле {name} должно иметь тип "
                f"{expected_type.__name__}"
            )

    return True
