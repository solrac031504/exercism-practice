<#
.SYNOPSIS
    Implement simple linked list (singly linked list) data structure.

.DESCRIPTION
    Implement two classes: Node and LinkedList
    Node should have these properties:
        - Data, contain the value of the node
        - Next, contain the reference to the next linked Node
    
    LinkedList's constrcutor should be able to accept : zero value, one single value, and an array of values to create the linked list.
    LinkedList should have these methods:
        - Size: returns how many elements in the list
        - Head: returns the current Node that is currently the head of the list.
        - Push: add a new Node to the beginning of the list.
        - Pop : remove a Node from the beginning of the list, returns the value of that Node.
        - Reverse : reverse the order of the list
        - ToArray : returns an array of the list in the correct order.

    Extra: implement enumberable behavior, e.g. can call Foreach-Object on the list. Remove the skipped test to run, only for local environment.

.EXAMPLE
    $list = [LinkedList]::new(@(1, 2, 3))

    $list.Pop()
    Returns: 3

    $list.Push(4)
    $list.ToArray()
    Returns: @(4, 2, 1)
#>
Class Node {
    [int]$Data
    [Node]$Next
    
    Node([int]$data, [Node]$next) {
        $this.Data = $data
        $this.Next = $next
    }
}

Class LinkedList {
    [Node]$ListHead
    
    LinkedList([int] $data) {
        $this.ListHead = [Node]::new($data, $null)
    }

    LinkedList() {}

    LinkedList([int[]]$array) {
        foreach ($data in $array) {
            $this.Push($data)
        }
    }

    [int] Size() {
        $count = 0
        $curr = $this.ListHead

        while ($curr -ne $null) {
            $count++
            $curr = $curr.Next
        }
        
        return $count
    }

    [Node] Head() {
        if ($this.ListHead -eq $null) {
            throw '*The list is empty*'
        }
        return $this.ListHead
    }

    Push([int] $data) {
        $head = $this.ListHead
        $newHead = [Node]::new($data, $head)
        $this.ListHead = $newHead
    }

    [int] Pop() {
        if ($this.ListHead -eq $null) {
            throw 'The list is empty'
        }

        $curr = $this.ListHead
        $next = $curr.Next

        $this.ListHead = $next
        $curr.Next = $null

        return $curr.Data
    }

    [void] Reverse() {
        if ($this.ListHead -eq $null) {
            return
        }

        $prev = $null
        $curr = $this.ListHead
        while ($curr -ne $null) {
            $next = $curr.Next
            $curr.Next = $prev
            $prev = $curr
            $curr = $next
        }

        $this.ListHead = $prev
    }

    [int[]] ToArray() {
        [int[]]$array = @()

        $curr = $this.ListHead
        while ($curr -ne $null) {
            $array += $curr.Data
            $curr = $curr.Next
        }

        return $array
    }
}