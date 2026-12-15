Function Get-ColorCodeValue() {
    <#
    .SYNOPSIS
    Translate a list of colors to their corresponding color code values.

    .DESCRIPTION
    Given 2 colors, take the first one and times it by 10 and add the second color to it.

    .PARAMETER Colors
    The colors to translate to their corresponding color codes.

    .EXAMPLE
    Get-ColorCodeValue -Colors @("black", "brown")
    #>
    [CmdletBinding()]
    Param(
        [string[]]$Colors
    )

    $bands = @("black", "brown", "red", "orange", "yellow", "green", "blue", "violet", "grey", "white")

    $first = $bands.IndexOf($Colors[0])
    $second = $bands.IndexOf($Colors[1])
    
    return $first * 10 + $second
}
