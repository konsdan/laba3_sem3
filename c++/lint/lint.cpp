#include <string>

#include "DoublyLinkedList.hpp"
#include "DynamicArray.hpp"
#include "HashSet.hpp"
#include "Queue.hpp"
#include "RBtree.hpp"
#include "SinglyLinkedList.hpp"
#include "Stack.hpp"

template class DynamicArray<int>;
template class DynamicArray<std::string>;
template class SinglyLinkedList<int>;
template class DoublyLinkedList<int>;
template class Queue<int>;
template class Stack<int>;
template class HashSet<int>;
template class HashSet<std::string>;
template class RBtree<int>;