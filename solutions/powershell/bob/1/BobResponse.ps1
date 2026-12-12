Function Get-BobResponse() {
    <#
    .SYNOPSIS
    Bob is a lackadaisical teenager. In conversation, his responses are very limited.
    
    .DESCRIPTION
    Bob is a lackadaisical teenager. In conversation, his responses are very limited.

    Bob answers 'Sure.' if you ask him a question.

    He answers 'Whoa, chill out!' if you yell at him.

    He answers 'Calm down, I know what I'm doing!' if you yell a question at him.

    He says 'Fine. Be that way!' if you address him without actually saying
    anything.

    He answers 'Whatever.' to anything else.
    
    .PARAMETER HeyBob
    The sentence you say to Bob.
    
    .EXAMPLE
    Get-BobResponse -HeyBob "Hi Bob"
    #>
    [CmdletBinding()]
    Param(
        [string]$HeyBob
    )

    # Silence
    if ([string]::IsNullOrWhitespace($HeyBob)) {
        return "Fine. Be that way!"
    }
    # Yell a question
    elseif ($HeyBob -cmatch '^[^a-z]*[A-Z]{2,}[^a-z]*\?$') {
        return "Calm down, I know what I'm doing!"
    }
    # Regular question
    elseif ($HeyBob -cmatch '^(\S|\r|\n)+(.|\r|\n)*\?\s*$') {
        return "Sure."
    }
    # Yell at him
    elseif ($HeyBob -cmatch '^[^a-z]*[A-Z]{2,}[^a-z]*$') {
        return "Whoa, chill out!"
    }
    # Default
    else {
        return "Whatever."
    }
}
