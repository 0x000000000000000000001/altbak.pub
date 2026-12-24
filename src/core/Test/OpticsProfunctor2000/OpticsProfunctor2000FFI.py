# FP-style native Python implementation (composed lenses, affines, traversals); preparation is outside the timed action.

from functools import reduce
from typing import Any, Callable, NamedTuple


class Discount(NamedTuple):
    tag: int
    val: int


class Price(NamedTuple):
    base: int
    tax: int
    discount: Discount


class Item(NamedTuple):
    sku: int
    qty: int
    price: Price


class Meta(NamedTuple):
    region: int
    priority: int


class Order(NamedTuple):
    id: int
    meta: Meta
    has_primary: bool
    primary: Item
    items: tuple[Item, ...]


class Lens(NamedTuple):
    get: Callable[[Any], Any]
    set: Callable[[Any, Any], Any]


def _mk_item(i: int) -> Item:
    m = i % 3
    if m == 0:
        disc = Discount(2, 10 + i)
    elif m == 1:
        disc = Discount(3, 5 + i)
    else:
        disc = Discount(0, 0)
    return Item(
        100 + i,
        (i % 5) + 1,
        Price(50 + i * 17, (i * 7 + 3) % 41, disc),
    )


def _compose_lens(outer: Lens, inner: Lens) -> Lens:
    return Lens(
        lambda s: inner.get(outer.get(s)),
        lambda s, a: outer.set(s, inner.set(outer.get(s), a)),
    )


def _over_lens(lens: Lens, f: Callable[[Any], Any], s: Any) -> Any:
    return lens.set(s, f(lens.get(s)))


_META_LENS = Lens(
    lambda o: o.meta,
    lambda o, m: Order(o.id, m, o.has_primary, o.primary, o.items),
)

_PRIORITY_LENS = Lens(
    lambda m: m.priority,
    lambda m, v: Meta(m.region, v),
)

_REGION_LENS = Lens(
    lambda m: m.region,
    lambda m, v: Meta(v, m.priority),
)

_ORDER_PRIORITY = _compose_lens(_META_LENS, _PRIORITY_LENS)
_ORDER_REGION = _compose_lens(_META_LENS, _REGION_LENS)


def _primary_base_preview(o: Order) -> int | None:
    return o.primary.price.base if o.has_primary else None


def _primary_base_over(o: Order, f: Callable[[int], int]) -> Order:
    if not o.has_primary:
        return o
    p = o.primary.price
    next_price = Price(f(p.base), p.tax, p.discount)
    next_primary = Item(o.primary.sku, o.primary.qty, next_price)
    return Order(o.id, o.meta, o.has_primary, next_primary, o.items)


def _primary_flat_preview(o: Order) -> int | None:
    if o.has_primary and o.primary.price.discount.tag == 2:
        return o.primary.price.discount.val
    return None


def _primary_flat_over(o: Order, f: Callable[[int], int]) -> Order:
    if not o.has_primary or o.primary.price.discount.tag != 2:
        return o
    p = o.primary.price
    next_disc = Discount(2, f(p.discount.val))
    next_price = Price(p.base, p.tax, next_disc)
    next_primary = Item(o.primary.sku, o.primary.qty, next_price)
    return Order(o.id, o.meta, o.has_primary, next_primary, o.items)


def _all_item_bases_over(o: Order, f: Callable[[int], int]) -> Order:
    next_items = tuple(
        Item(it.sku, it.qty, Price(f(it.price.base), it.price.tax, it.price.discount))
        for it in o.items
    )
    return Order(o.id, o.meta, o.has_primary, o.primary, next_items)


def _all_item_bases_fold_sum(o: Order) -> int:
    return reduce(lambda s, it: s + it.price.base, o.items, 0)


def _all_item_taxes_traverse_ok(o: Order, f: Callable[[int], int | None]) -> Order | None:
    next_items: list[Item] = []
    for it in o.items:
        p = it.price
        v = f(p.tax)
        if v is None:
            return None
        next_items.append(Item(it.sku, it.qty, Price(p.base, v, p.discount)))
    return Order(o.id, o.meta, o.has_primary, o.primary, tuple(next_items))


def _all_item_qtys_fold_sum(o: Order) -> int:
    return reduce(lambda s, it: s + it.qty, o.items, 0)


def makeAction(_size: int) -> Callable[[int], int]:
    items0 = tuple(_mk_item(i + 1) for i in range(6))
    ord0 = Order(42, Meta(7, 3), True, _mk_item(0), items0)

    def _step(state: tuple[Order, int], idx: int) -> tuple[Order, int]:
        ord_cur, acc = state
        o1 = _over_lens(_ORDER_PRIORITY, lambda p: (p + idx * 3 + 1) % 1009, ord_cur)
        o2 = _ORDER_REGION.set(o1, (_ORDER_PRIORITY.get(o1) + idx) % 97)
        reg = _ORDER_REGION.get(o2)
        o3 = _primary_base_over(o2, lambda b: (b + reg + 7) % 1000003)
        o4 = _primary_flat_over(o3, lambda d: (d + 5) % 251)
        flat_val = _primary_flat_preview(o4)
        flat_int = flat_val if flat_val is not None else 0
        o5 = _all_item_bases_over(o4, lambda b: (b + flat_int + 1) % 1000003)
        updated = _all_item_taxes_traverse_ok(
            o5,
            lambda t: None if (idx % 16 == 15 and t % 5 == 0) else (t + 1) % 503,
        )
        o6 = updated if updated is not None else o5
        base_sum = _all_item_bases_fold_sum(o6)
        qty_sum = _all_item_qtys_fold_sum(o6)
        p_base_opt = _primary_base_preview(o6)
        p_base = p_base_opt if p_base_opt is not None else 0
        prio = _ORDER_PRIORITY.get(o6)
        next_acc = (acc + base_sum + qty_sum * 3 + p_base + prio + flat_int) % 1000003
        return (o6, next_acc)

    def _run(n: int) -> int:
        _, acc = reduce(_step, range(n), (ord0, 0))
        return acc

    return _run
