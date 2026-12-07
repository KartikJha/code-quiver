def trigger_generate_subsets():
    test_cases = int(input('Enter number of test cases').strip())
    
    result = []
    
    for i in range(test_cases):
        set_s = input('Enter elements of the set separated by commas')
        
        set_l = [int(ele.strip()) for ele in set_s.split(sep=',')]
            
        print(set_l)
        
        generate_subsets(set_l, 1, 'i', [set_l[0]], result)
        
        generate_subsets(set_l, 1, 'e', [], result)
        
    return result

def generate_subsets(arr, i, mode, curr_sub, result_arr):
    if i == len(arr):
        result_arr.append(curr_sub)
        return result_arr
    
    generate_subsets(arr, i + 1, 'e', curr_sub, result_arr)
   
    updated_curr_sub = curr_sub.copy()
    
    updated_curr_sub.append(arr[i])
    
    generate_subsets(arr, i + 1, 'i', updated_curr_sub, result_arr)
        
subs = trigger_generate_subsets()

print(f'Subsets: \n {subs} \n Count: {len(subs)}')


