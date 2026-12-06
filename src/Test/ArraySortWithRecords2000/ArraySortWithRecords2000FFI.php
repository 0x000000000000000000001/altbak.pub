<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $items = [];
        for ($i = 0; $i < $size; $i++) {
            $items[] = (object)[
                'id' => $i,
                'score' => ($i * 97 + 31) % 503,
                'tag' => 'item_' . ($i % 17),
            ];
        }
        return function ($count) use ($items) {
            $sorted = $count === \count($items) ? $items : \array_slice($items, 0, $count);
            \usort($sorted, function ($a, $b) {
                return $a->score <=> $b->score;
            });
            $idx = 0;
            return \array_reduce($sorted, function ($acc, $r) use (&$idx) {
                $idx++;
                return ($acc + $idx * ($r->score + 1) + $r->id) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
