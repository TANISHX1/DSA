/**
 * Definition for a binary tree node.
 * struct TreeNode {
 *     int val;
 *     struct TreeNode *left;
 *     struct TreeNode *right;
 * };
 */
/**
 * Note: The returned array must be malloced, assume caller calls free().
 */
void Traverse (struct TreeNode* root,int *returnSize,int*buffer){
    if(!root){
        return  ;
    }
    Traverse(root->left,returnSize,buffer);
    Traverse(root->right,returnSize,buffer);
    // printf("%d\t",root->val);
    buffer[(*returnSize)++]= root->val;
}

int* postorderTraversal(struct TreeNode* root, int* returnSize) {
    
    *returnSize =0;
    if(!root){
        return NULL;
    }
    int* buffer = (int *)malloc(100*sizeof(int));
    // if(!buffer){
    //     return NULL;
    // }
    Traverse(root,returnSize,buffer);
    return buffer ;
}