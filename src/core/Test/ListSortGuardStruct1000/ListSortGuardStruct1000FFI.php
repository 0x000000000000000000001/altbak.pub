<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $items = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i === 0) {
                $deps = [];
            } elseif ($i === 1) {
                $deps = [0];
            } elseif ($i < 5) {
                $deps = [$i - 1, $i - 2];
            } else {
                $deps = [$i - 1, $i - 2, ($i * 7) % $i, ($i * 13 + 1) % $i];
            }
            $items[] = (object)[
                'id' => $i,
                'name' => 'mod_' . $i,
                'weight' => ($i * 17 + 3) % 97,
                'tag' => $i % 7,
                'deps' => $deps,
            ];
        }
        return function ($count) use ($items) {
            $visited = \array_fill(0, $count, false);
            $stk = [];
            for ($i = $count - 1; $i >= 0; $i--) {
                $stk[] = $i;
            }
            $sorted = [];
            while (!empty($stk)) {
                $top = \array_pop($stk);
                if (!\is_int($top)) {
                    $sorted[] = $top;
                } elseif ($top >= 0 && $top < $count && !$visited[$top]) {
                    $visited[$top] = true;
                    $it = $items[$top];
                    $stk[] = $it;
                    for ($j = \count($it->deps) - 1; $j >= 0; $j--) {
                        $stk[] = $it->deps[$j];
                    }
                }
            }
            return \array_reduce($sorted, function ($acc, $it) {
                return ($acc * 31 + $it->id * 7 + $it->weight + $it->tag) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
