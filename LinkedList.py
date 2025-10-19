class Node:
    def __init__(self, val):
        self.val = val
        self.next = None

class LinkedList():
    def __init__(self):
        self.head = None

    def insertAtBeginning(self, v):
        newNode = Node(v)

        if self.head is  None:
            self.head = newNode
        else:
            newNode.next = self.head
            self.head = newNode

    def insertAtEnd(self, v):
        newNode = Node(v)
        if(self.head is None):
            self.head = newNode
        temp = self.head

        while (temp.next is not None):
            temp = temp.next
        
        temp.next = newNode 

    def insertAtIndex(self, index, v):
        curLen = self.size()
        if(index < 0 or index >= curLen):
            raise IndexError("index out of bounds") 

        if(index == 0):
            self.insertAtBeginning(v)
            return

        if(index is curLen):
            self.insertAtEnd(v)
            return

        count = 0
        newNode = Node(v)
        temp = self.head

        while(index != count+1):
            count += 1
            temp = temp.next

        nextNode = temp.next
        temp.next = newNode
        newNode.next = nextNode

    def deleteFromBeginning(self):
        if(self.head is None):
            return
        temp = self.head
        self.head = self.head.next
        temp.next = None

    def deleteFromEnd(self):
        if(self.head is None):
            return
        temp = self.head

        while temp.next.next is not None:
            temp = temp.next

        temp.next = None

    def deleteNode(self, v):
        if (self.head is None):
            return

        if self.head.val == v:
            self.deleteFromBeginning()
            return

        temp = self.head

        while(temp.next is not None and temp.next.val != v):
            temp = temp.next

        if(temp.next is None):
            return
        
        targetNode = temp.next
        
        if targetNode.next is None:
            temp.next = None
            return

        temp.next = targetNode.next
        targetNode.next = None


    def deleteAtIndex(self, index):
        count = 0

        if (self.head is None):
            return

        if index < 0 or index >= self.size():
            raise IndexError("Index out of bounds")

        if index == 0:
            self.deleteFromBeginning()
            return
        
        if index == self.size() -1:
            self.deleteFromEnd()
            return

        temp = self.head

        while(count+1  != index):
            temp = temp.next
            count += 1

        targetNode = temp.next
        
        if targetNode.next is None:
            temp.next = None
            return

        temp.next = targetNode.next
        targetNode.next = None

    def size(self):
        count = 0
        if (self.head is None):
            return 0
        temp = self.head
        while(temp is not None):
            count+=1
            temp = temp.next
        return count

    def display(self):
        count = 0
        if (self.head is None):
            return 
        temp = self.head
        while(temp is not None):
            print("index ", count, " value: ", temp.val)
            count+=1
            temp = temp.next
        return 


