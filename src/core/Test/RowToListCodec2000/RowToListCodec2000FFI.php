<?php
// FP-style native PHP implementation (immutable nested records & field codecs); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $p0 = (object)[
            'id' => 11,
            'flags' => (object)['active' => true, 'priority' => 5, 'hasBonus' => true, 'bonus' => 19],
            'metrics' => (object)['score' => 42, 'delta' => 9, 'cap' => 500],
            'tag' => 3,
        ];

        $hashInt = function ($x) {
            return ($x * 31 + 17) % 1000003;
        };
        $hashBool = function ($b) {
            return $b ? 1231 : 1237;
        };
        $hashMaybe = function ($has, $v) use ($hashInt) {
            if (!$has) {
                return 7;
            }
            return ($hashInt($v) * 3 + 11) % 1000003;
        };
        $combine = function ($hTail, $keyLen, $fieldHash) {
            $hHead = ($keyLen * 131 + $fieldHash) % 1000003;
            return ($hTail * 37 + $hHead) % 1000003;
        };
        $hashFlags = function ($f) use ($combine, $hashInt, $hashMaybe, $hashBool) {
            $h = 17;
            $h = $combine($h, \strlen('priority'), $hashInt($f->priority));
            $h = $combine($h, \strlen('bonus'), $hashMaybe($f->hasBonus, $f->bonus));
            $h = $combine($h, \strlen('active'), $hashBool($f->active));
            return $h;
        };
        $hashMetrics = function ($m) use ($combine, $hashInt) {
            $h = 17;
            $h = $combine($h, \strlen('score'), $hashInt($m->score));
            $h = $combine($h, \strlen('delta'), $hashInt($m->delta));
            $h = $combine($h, \strlen('cap'), $hashInt($m->cap));
            return $h;
        };
        $hashPayload = function ($p) use ($combine, $hashInt, $hashMetrics, $hashFlags) {
            $h = 17;
            $h = $combine($h, \strlen('tag'), $hashInt($p->tag));
            $h = $combine($h, \strlen('metrics'), $hashMetrics($p->metrics));
            $h = $combine($h, \strlen('id'), $hashInt($p->id));
            $h = $combine($h, \strlen('flags'), $hashFlags($p->flags));
            return $h;
        };
        $eqPayload = function ($a, $b) {
            return $a->id === $b->id
                && $a->tag === $b->tag
                && $a->flags->active === $b->flags->active
                && $a->flags->priority === $b->flags->priority
                && $a->flags->hasBonus === $b->flags->hasBonus
                && $a->flags->bonus === $b->flags->bonus
                && $a->metrics->score === $b->metrics->score
                && $a->metrics->delta === $b->metrics->delta
                && $a->metrics->cap === $b->metrics->cap;
        };
        $stepInt = function ($d, $x) {
            return ($x + $d + 3) % 1000003;
        };
        $stepBool = function ($d, $b) {
            return (($d % 2) === 1) ? !$b : $b;
        };
        $stepMaybe = function ($d, $has, $v) {
            if (!$has) {
                return [true, $d % 97];
            }
            if ((($v + $d) % 7) === 0) {
                return [false, 0];
            }
            return [true, ($v + $d + 5) % 251];
        };
        $stepPayload = function ($d, $cur) use ($stepInt, $stepBool, $stepMaybe) {
            [$hasB, $bVal] = $stepMaybe($d, $cur->flags->hasBonus, $cur->flags->bonus);
            return (object)[
                'id' => $stepInt($d, $cur->id),
                'flags' => (object)[
                    'active' => $stepBool($d, $cur->flags->active),
                    'priority' => $stepInt($d, $cur->flags->priority),
                    'hasBonus' => $hasB,
                    'bonus' => $bVal,
                ],
                'metrics' => (object)[
                    'score' => $stepInt($d, $cur->metrics->score),
                    'delta' => $stepInt($d, $cur->metrics->delta),
                    'cap' => $stepInt($d, $cur->metrics->cap),
                ],
                'tag' => $stepInt($d, $cur->tag),
            ];
        };

        return function ($n) use ($p0, $stepPayload, $eqPayload, $hashPayload) {
            $cur = $p0;
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $d = ($i * 5 + 1) % 53;
                $next = $stepPayload($d, $cur);
                $same = $eqPayload($cur, $next) ? 1 : 0;
                $h = $hashPayload($next);
                $acc = ($acc + $h + $same) % 1000003;
                $cur = $next;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
