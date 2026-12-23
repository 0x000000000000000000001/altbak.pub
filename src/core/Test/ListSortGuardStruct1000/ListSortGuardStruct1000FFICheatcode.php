<?php
// Imperative native PHP implementation; preparation is outside the timed action.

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
            $items[$i] = (object)[
                'id' => $i,
                'name' => 'mod_' . $i,
                'weight' => ($i * 17 + 3) % 97,
                'tag' => $i % 7,
                'deps' => $deps,
            ];
        }
        return function ($count) use ($items) {
            $visited = \array_fill(0, $count, 0);
            $stk = [];
            for ($i = $count - 1; $i >= 0; $i--) {
                $stk[] = $i;
            }
            $acc = 0;
            while (!empty($stk)) {
                $top = \array_pop($stk);
                if (!\is_int($top)) {
                    $acc = ($acc * 31 + $top->id * 7 + $top->weight + $top->tag) % 1000003;
                } elseif ($top >= 0 && $top < $count && !$visited[$top]) {
                    $visited[$top] = 1;
                    $it = $items[$top];
                    $stk[] = $it;
                    $deps = $it->deps;
                    for ($j = \count($deps) - 1; $j >= 0; $j--) {
                        $stk[] = $deps[$j];
                    }
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
