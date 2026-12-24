# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(n: int) -> int:
        pid = 11
        active = True
        priority = 5
        has_bonus = True
        bonus = 19
        score = 42
        delta = 9
        cap = 500
        tag = 3
        acc = 0

        for i in range(n):
            d = (i * 5 + 1) % 53
            n_id = (pid + d + 3) % 1000003
            n_tag = (tag + d + 3) % 1000003
            n_active = (not active) if (d & 1) == 1 else active
            n_priority = (priority + d + 3) % 1000003
            if not has_bonus:
                n_has_bonus = True
                n_bonus = d % 97
            elif (bonus + d) % 7 == 0:
                n_has_bonus = False
                n_bonus = 0
            else:
                n_has_bonus = True
                n_bonus = (bonus + d + 5) % 251
            n_score = (score + d + 3) % 1000003
            n_delta = (delta + d + 3) % 1000003
            n_cap = (cap + d + 3) % 1000003

            same = (
                1
                if (
                    pid == n_id
                    and active == n_active
                    and priority == n_priority
                    and has_bonus == n_has_bonus
                    and bonus == n_bonus
                    and score == n_score
                    and delta == n_delta
                    and cap == n_cap
                    and tag == n_tag
                )
                else 0
            )

            pid = n_id
            active = n_active
            priority = n_priority
            has_bonus = n_has_bonus
            bonus = n_bonus
            score = n_score
            delta = n_delta
            cap = n_cap
            tag = n_tag

            h_bonus = (((bonus * 31 + 17) % 1000003) * 3 + 11) % 1000003 if has_bonus else 7
            h_active = 1231 if active else 1237

            hf = (17 * 37 + ((8 * 131 + ((priority * 31 + 17) % 1000003)) % 1000003)) % 1000003
            hf = (hf * 37 + ((5 * 131 + h_bonus) % 1000003)) % 1000003
            hf = (hf * 37 + ((6 * 131 + h_active) % 1000003)) % 1000003

            hm = (17 * 37 + ((5 * 131 + ((score * 31 + 17) % 1000003)) % 1000003)) % 1000003
            hm = (hm * 37 + ((5 * 131 + ((delta * 31 + 17) % 1000003)) % 1000003)) % 1000003
            hm = (hm * 37 + ((3 * 131 + ((cap * 31 + 17) % 1000003)) % 1000003)) % 1000003

            hp = (17 * 37 + ((3 * 131 + ((tag * 31 + 17) % 1000003)) % 1000003)) % 1000003
            hp = (hp * 37 + ((7 * 131 + hm) % 1000003)) % 1000003
            hp = (hp * 37 + ((2 * 131 + ((pid * 31 + 17) % 1000003)) % 1000003)) % 1000003
            hp = (hp * 37 + ((5 * 131 + hf) % 1000003)) % 1000003

            acc = (acc + hp + same) % 1000003

        return acc

    return _run
