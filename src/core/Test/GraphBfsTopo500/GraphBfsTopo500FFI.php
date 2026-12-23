<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $graph = [];
        for ($u = 0; $u < $size; $u++) {
            $graph[$u] = [($u * 3 + 1) % $size, ($u * 7 + 5) % $size, ($u + 13) % $size];
        }
        return function ($count) use ($graph) {
            $visited = [0 => true];
            $front = null;
            $back = (object)['h' => [0, 0], 't' => null];
            $acc = 0;
            for (;;) {
                if ($front === null) {
                    if ($back === null) {
                        break;
                    }
                    while ($back !== null) {
                        $front = (object)['h' => $back->h, 't' => $front];
                        $back = $back->t;
                    }
                }
                $pair = $front->h;
                $node = $pair[0];
                $depth = $pair[1];
                $front = $front->t;
                foreach ($graph[$node] ?? [] as $next) {
                    if (!isset($visited[$next])) {
                        $visited[$next] = true;
                        $back = (object)['h' => [$next, $depth + 1], 't' => $back];
                    }
                }
                $acc = ($acc + $node * 17 + $depth * 31) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
