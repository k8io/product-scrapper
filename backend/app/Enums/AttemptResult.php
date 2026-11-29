<?php

namespace App\Enums;

enum AttemptResult: string
{
    case Success = 'Successfully parsed';
    case ConnectionFailed = 'Connection failed';
    case HttpError = 'Unexpected HTTP status';
    case Captcha = 'CAPTCHA detected';

    public function color(): string
    {
        return match ($this) {
            self::Success => 'green',
            self::ConnectionFailed => 'red',
            self::HttpError, self::Captcha => 'yellow',
        };
    }
}