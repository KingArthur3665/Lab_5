
from datetime import datetime
from typing import get_type_hints, get_origin, get_args


def to_dict(obj):
    """Преобразует объект в словарь рекурсивно."""

    if isinstance(obj, datetime):
        return obj.isoformat()

    if isinstance(obj, list):
        return [to_dict(item) for item in obj]

    if isinstance(obj, dict):
        return {key: to_dict(value) for key, value in obj.items()}

    if hasattr(obj, "__dict__"):
        return {
            key: to_dict(value)
            for key, value in obj.__dict__.items()
        }

    return obj


def from_dict(cls, data):
    """Восстанавливает объект класса из словаря."""

    hints = get_type_hints(cls)
    values = {}

    for key, value in data.items():
        if key not in hints:
            values[key] = value
            continue

        field_type = hints[key]
        origin = get_origin(field_type)
        args = get_args(field_type)

        if field_type == datetime:
            values[key] = datetime.fromisoformat(value)

        elif origin == list and args:
            item_type = args[0]
            values[key] = [
                from_dict(item_type, item)
                if isinstance(item, dict)
                else item
                for item in value
            ]

        elif isinstance(value, dict) and isinstance(field_type, type):
            values[key] = from_dict(field_type, value)

        else:
            values[key] = value

    return cls(**values)
