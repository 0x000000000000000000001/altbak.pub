<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        // A reference belongs to one invocation, never to the prepared fixture.
        return function ($count) {
            $ref = (object) ['value' => 0];
            for ($i = 1; $i <= $count; $i++) {
                $ref->value = $i;
            }
            return $ref->value;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
