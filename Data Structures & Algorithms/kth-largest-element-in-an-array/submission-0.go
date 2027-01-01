func findKthLargest(nums []int, k int) int {
    var rs[]int
    for i:=0;i<len(nums);i++{
        if len(rs)<k{
            rs=append(rs, nums[i])
            curr:=len(rs)-1
            for curr>0 && rs[curr]<rs[(curr-1)/2] {
                tmp:=rs[curr]
                rs[curr]=rs[(curr-1)/2]
                rs[(curr-1)/2]=tmp
                curr=(curr-1)/2
            }
        } else if nums[i]>=rs[0] {
            rs[0]=nums[i]
            curr:=0
			for {
				smallest:=curr
				left:=2*curr+1
				right:=2*curr+2
				if left<k && rs[left]<rs[smallest] {
					smallest=left
				}
				if right<k && rs[right]<rs[smallest] {
					smallest = right
				}
				if smallest==curr {
					break
				}
				rs[curr],rs[smallest] = rs[smallest],rs[curr]
				curr=smallest
			}
        }
    }
    return rs[0]   
}

