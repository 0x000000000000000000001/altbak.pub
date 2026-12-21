<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $items = [];
        for ($i = 0; $i < $size; $i++) {
            $items[$i] = (object)[
                'id' => $i,
                'score' => ($i * 97 + 31) % 503,
                'tag' => 'item_' . ($i % 17),
            ];
        }
        return function ($count) use ($items) {
            $out = $count === \count($items) ? $items : \array_slice($items, 0, $count);
            \usort($out, function ($a, $b) {
                return $a->score <=> $b->score;
            });
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $r = $out[$i];
                $acc = ($acc + ($i + 1) * ($r->score + 1) + $r->id) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
