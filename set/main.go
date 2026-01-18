package main

type MyHashSet struct {
	Set map[int]struct{}
}

func Constructor() MyHashSet {
	return MyHashSet{
		Set: make(map[int]struct{}),
	}
}

func (this *MyHashSet) Add(key int) {
	this.Set[key] = struct{}{}
}

func (this *MyHashSet) Remove(key int) {
	delete(this.Set, key)
}

func (this *MyHashSet) Contains(key int) bool {
	_, exists := this.Set[key]
	return exists
}

/**
 * Your MyHashSet object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(key);
 * obj.Remove(key);
 * param_3 := obj.Contains(key);
 */
